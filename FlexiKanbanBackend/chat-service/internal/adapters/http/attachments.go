package http

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"mime/multipart"
	nethttp "net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	projectservice "github.com/flexi-kanban/chat-service/internal/adapters/projectservice"
	chatapp "github.com/flexi-kanban/chat-service/internal/app"
	"github.com/flexi-kanban/chat-service/internal/domain"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

const (
	maxAttachmentFieldBytes      int64  = 64 << 10
	maxAttachmentNameRunes              = 140
	maxAttachmentBaseNameRunes          = 90
	maxZipEntries                       = 150
	maxZipCompressionRatio       uint64 = 25
	maxZipTotalUncompressedBytes uint64 = 80 << 20
	staleIncomingFileTTL                = 30 * time.Minute
)

var (
	errAttachmentInvalid     = errors.New("invalid attachment")
	errAttachmentUnsupported = errors.New("unsupported attachment type")
	errAttachmentUnsafe      = errors.New("attachment failed security checks")
	errAttachmentTooLarge    = errors.New("attachment too large")
	errAttachmentFieldLarge  = errors.New("attachment field is too large")
	errAttachmentStorageFull = errors.New("attachment storage limit exceeded")

	safeStorageNamePattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{1,220}$`)
	safeChatIDPattern      = regexp.MustCompile(`^[A-Za-z0-9_-]{1,128}$`)
	fileNameSafePattern    = regexp.MustCompile(`[^A-Za-z0-9._-]+`)
	suspiciousTextPattern  = regexp.MustCompile(`(?i)<\s*script|<\?php|powershell|cmd\.exe|/bin/sh|wscript|cscript|base64_decode|eval\(`)
)

var executableExtensions = map[string]struct{}{
	".exe": {}, ".dll": {}, ".bat": {}, ".cmd": {}, ".com": {}, ".msi": {}, ".scr": {},
	".ps1": {}, ".vbs": {}, ".js": {}, ".jar": {}, ".sh": {}, ".bash": {}, ".zsh": {},
	".py": {}, ".rb": {}, ".php": {}, ".pl": {}, ".apk": {}, ".deb": {}, ".rpm": {},
}

var nestedArchiveExtensions = map[string]struct{}{
	".zip": {}, ".7z": {}, ".rar": {}, ".tar": {}, ".gz": {}, ".bz2": {}, ".xz": {}, ".tgz": {},
}

type storedAttachmentFile struct {
	path    string
	size    int64
	modTime time.Time
}

type attachmentMaintenanceResult struct {
	totalBytes   int64
	removedBytes int64
	removedFiles int
}

func isMultipartContentType(contentType string) bool {
	return strings.HasPrefix(strings.ToLower(strings.TrimSpace(contentType)), "multipart/form-data")
}

func (s *Server) handlePostMessageMultipart(
	w nethttp.ResponseWriter,
	r *nethttp.Request,
	chatType domain.ChatType,
	chatID string,
	claims *projectservice.TokenClaims,
	internal bool,
) {
	r.Body = nethttp.MaxBytesReader(w, r.Body, s.attachmentMaxRequestBytes)
	reader, err := r.MultipartReader()
	if err != nil {
		httpError(w, nethttp.StatusBadRequest, "invalid multipart payload")
		return
	}

	var (
		content            string
		status             string
		attributesRaw      string
		totalAttachmentRaw int64
		sender             = messageSenderPayload{}
		attachments        = make([]domain.MessageAttachment, 0, 2)
		savedPaths         = make([]string, 0, 2)
	)
	cleanupFiles := true
	defer func() {
		if !cleanupFiles {
			return
		}
		for _, filePath := range savedPaths {
			_ = os.Remove(filePath)
		}
	}()

	for {
		part, nextErr := reader.NextPart()
		if errors.Is(nextErr, io.EOF) {
			break
		}
		if nextErr != nil {
			statusCode, message := mapMultipartReadError(nextErr)
			httpError(w, statusCode, message)
			return
		}

		fieldName := strings.ToLower(strings.TrimSpace(part.FormName()))
		if part.FileName() != "" {
			if len(attachments) >= s.attachmentMaxFiles {
				part.Close()
				httpError(w, nethttp.StatusBadRequest, fmt.Sprintf("too many attachments, max is %d", s.attachmentMaxFiles))
				return
			}
			attachment, storedPath, saveErr := s.saveAttachmentPart(chatType, chatID, part)
			part.Close()
			if saveErr != nil {
				statusCode, message := mapAttachmentError(saveErr)
				httpError(w, statusCode, message)
				return
			}
			totalAttachmentRaw += attachment.SizeBytes
			if totalAttachmentRaw > s.attachmentMaxTotalBytes {
				_ = os.Remove(storedPath)
				httpError(w, nethttp.StatusRequestEntityTooLarge, fmt.Sprintf("total attachments exceed %d bytes", s.attachmentMaxTotalBytes))
				return
			}
			attachments = append(attachments, attachment)
			savedPaths = append(savedPaths, storedPath)
			continue
		}

		value, fieldErr := readMultipartField(part, maxAttachmentFieldBytes)
		part.Close()
		if fieldErr != nil {
			statusCode, message := mapAttachmentError(fieldErr)
			httpError(w, statusCode, message)
			return
		}
		switch fieldName {
		case "content":
			content = value
		case "status":
			status = value
		case "attributes":
			attributesRaw = value
		case "sender_user_id":
			sender.UserID = value
		case "sender_display_name":
			sender.DisplayName = value
		case "sender_avatar_url":
			sender.AvatarURL = value
		case "sender_role":
			sender.Role = value
		default:
		}
	}

	attributes, err := parseMultipartAttributes(attributesRaw)
	if err != nil {
		statusCode, message := mapAttachmentError(err)
		httpError(w, statusCode, message)
		return
	}

	content = strings.TrimSpace(content)
	if content == "" && len(attachments) == 0 {
		httpError(w, nethttp.StatusBadRequest, "content or at least one file is required")
		return
	}
	msg := domain.Message{
		ChatID:   chatID,
		ChatType: chatType,
		Sender: domain.MessageSender{
			UserID:      strings.TrimSpace(sender.UserID),
			DisplayName: strings.TrimSpace(sender.DisplayName),
			AvatarURL:   strings.TrimSpace(sender.AvatarURL),
			Role:        strings.TrimSpace(sender.Role),
		},
		Content:     content,
		Attachments: attachments,
		Status:      strings.TrimSpace(status),
		Attributes:  attributes,
	}
	if !internal && claims != nil && claims.UserID != "" {
		applySenderDefaults(&msg, claims)
	}

	created, postErr := s.usecase.PostMessage(r.Context(), msg)
	if postErr != nil {
		httpError(w, nethttp.StatusInternalServerError, postErr.Error())
		return
	}
	safeMode := !internal && claims != nil && claims.SafeMode
	notice := ""
	if safeMode && strings.TrimSpace(created.Content) != "" {
		moderated, waitNotice, waitErr := s.waitForSingleMessageModeration(r.Context(), *created)
		if waitErr != nil {
			httpError(w, nethttp.StatusInternalServerError, waitErr.Error())
			return
		}
		created = &moderated
		notice = waitNotice
	}

	cleanupFiles = false
	s.broadcastMessage(*created)
	resp := toMessageResponse(s.decorateMessageForClient(*created), safeMode)
	if notice != "" {
		resp.ModerationPending = true
		resp.ModerationNotice = notice
	}
	httpJSONStatus(w, nethttp.StatusCreated, resp)
}

func (s *Server) handleDownloadAttachment(w nethttp.ResponseWriter, r *nethttp.Request) {
	chatType, chatID, err := parseChatPath(r)
	if err != nil {
		httpError(w, nethttp.StatusBadRequest, err.Error())
		return
	}
	if _, _, status, authErr := s.authorizeChatRequest(r, chatType, chatID); authErr != nil {
		httpError(w, status, authErr.Error())
		return
	}

	storageName := strings.TrimSpace(chi.URLParam(r, "storageName"))
	filePath, err := s.attachmentPath(chatType, chatID, storageName)
	if err != nil {
		httpError(w, nethttp.StatusBadRequest, err.Error())
		return
	}

	file, err := os.Open(filePath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			httpError(w, nethttp.StatusNotFound, "attachment not found")
			return
		}
		httpError(w, nethttp.StatusInternalServerError, "failed to open attachment")
		return
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		httpError(w, nethttp.StatusInternalServerError, "failed to read attachment metadata")
		return
	}
	if info.IsDir() {
		httpError(w, nethttp.StatusNotFound, "attachment not found")
		return
	}

	sniff := make([]byte, 512)
	readBytes, _ := io.ReadFull(file, sniff)
	contentType := nethttp.DetectContentType(sniff[:readBytes])
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		httpError(w, nethttp.StatusInternalServerError, "failed to stream attachment")
		return
	}

	displayName := sanitizeDownloadName(extractOriginalFileName(storageName))
	disposition := "attachment"
	if strings.HasPrefix(strings.ToLower(contentType), "image/") {
		disposition = "inline"
	}

	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Disposition", fmt.Sprintf("%s; filename=\"%s\"", disposition, displayName))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "private, no-store")
	w.WriteHeader(nethttp.StatusOK)
	_, _ = io.Copy(w, file)
}

func (s *Server) saveAttachmentPart(chatType domain.ChatType, chatID string, part *multipart.Part) (domain.MessageAttachment, string, error) {
	fileName, ext, err := sanitizeUploadFileName(part.FileName())
	if err != nil {
		return domain.MessageAttachment{}, "", err
	}

	dirPath, err := s.ensureAttachmentDir(chatType, chatID)
	if err != nil {
		return domain.MessageAttachment{}, "", err
	}
	tmpFile, err := os.CreateTemp(dirPath, ".incoming-*")
	if err != nil {
		return domain.MessageAttachment{}, "", err
	}
	tmpPath := tmpFile.Name()

	defer func() {
		_ = tmpFile.Close()
	}()

	sniff, sizeBytes, err := writePartToFileWithLimit(tmpFile, part, s.attachmentMaxFileBytes)
	if err != nil {
		_ = os.Remove(tmpPath)
		return domain.MessageAttachment{}, "", err
	}
	if err := tmpFile.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return domain.MessageAttachment{}, "", err
	}

	kind, contentType, err := validateAttachmentFile(tmpPath, sizeBytes, sniff, ext)
	if err != nil {
		_ = os.Remove(tmpPath)
		return domain.MessageAttachment{}, "", err
	}
	if err := s.runAttachmentMaintenance("upload", tmpPath); err != nil {
		_ = os.Remove(tmpPath)
		return domain.MessageAttachment{}, "", err
	}
	checksum, err := fileSHA256(tmpPath)
	if err != nil {
		_ = os.Remove(tmpPath)
		return domain.MessageAttachment{}, "", err
	}
	moderationHash, err := chatapp.ComputeAttachmentModerationHash(tmpPath, kind, contentType)
	if err != nil {
		_ = os.Remove(tmpPath)
		return domain.MessageAttachment{}, "", err
	}

	attachmentID := uuid.NewString()
	storageName := fmt.Sprintf("%s_%s", attachmentID, fileName)
	finalPath, err := s.attachmentPath(chatType, chatID, storageName)
	if err != nil {
		_ = os.Remove(tmpPath)
		return domain.MessageAttachment{}, "", err
	}
	if err := os.Rename(tmpPath, finalPath); err != nil {
		_ = os.Remove(tmpPath)
		return domain.MessageAttachment{}, "", err
	}
	_ = os.Chmod(finalPath, 0o640)

	attachment := domain.MessageAttachment{
		ID:                attachmentID,
		Kind:              kind,
		FileName:          fileName,
		URL:               s.buildAttachmentURL(chatType, chatID, storageName),
		ContentType:       contentType,
		SizeBytes:         sizeBytes,
		SHA256:            checksum,
		NeedsBlur:         false,
		ModerationPending: kind == domain.AttachmentKindImage && strings.TrimSpace(moderationHash) != "",
		ModerationHash:    moderationHash,
	}
	return attachment, finalPath, nil
}

func (s *Server) ensureAttachmentDir(chatType domain.ChatType, chatID string) (string, error) {
	return s.attachmentDir(chatType, chatID, true)
}

func (s *Server) attachmentDir(chatType domain.ChatType, chatID string, create bool) (string, error) {
	if !safeChatIDPattern.MatchString(chatID) {
		return "", errAttachmentInvalid
	}
	root := filepath.Clean(s.attachmentStorageDir)
	dirPath := filepath.Clean(filepath.Join(root, string(chatType), chatID))
	if dirPath != root && !strings.HasPrefix(dirPath, root+string(os.PathSeparator)) {
		return "", errAttachmentInvalid
	}
	if create {
		if err := os.MkdirAll(dirPath, 0o750); err != nil {
			return "", err
		}
	}
	return dirPath, nil
}

func (s *Server) attachmentPath(chatType domain.ChatType, chatID, storageName string) (string, error) {
	if !safeStorageNamePattern.MatchString(storageName) {
		return "", errAttachmentInvalid
	}
	dirPath, err := s.attachmentDir(chatType, chatID, false)
	if err != nil {
		return "", err
	}
	filePath := filepath.Clean(filepath.Join(dirPath, storageName))
	if filePath != dirPath && !strings.HasPrefix(filePath, dirPath+string(os.PathSeparator)) {
		return "", errAttachmentInvalid
	}
	return filePath, nil
}

func (s *Server) buildAttachmentURL(chatType domain.ChatType, chatID, storageName string) string {
	return fmt.Sprintf("/api/v1/chats/%s/%s/attachments/%s", chatType, chatID, storageName)
}

func parseMultipartAttributes(raw string) (map[string]string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	var attrs map[string]string
	if err := json.Unmarshal([]byte(raw), &attrs); err != nil {
		return nil, errAttachmentInvalid
	}
	if len(attrs) == 0 {
		return map[string]string{}, nil
	}
	out := make(map[string]string, len(attrs))
	for key, value := range attrs {
		nKey := strings.TrimSpace(key)
		nVal := strings.TrimSpace(value)
		if nKey == "" {
			continue
		}
		if utf8.RuneCountInString(nKey) > 128 || utf8.RuneCountInString(nVal) > 2048 {
			return nil, errAttachmentInvalid
		}
		if hasInvalidControlChars(nKey) || hasInvalidControlChars(nVal) {
			return nil, errAttachmentInvalid
		}
		out[nKey] = nVal
	}
	return out, nil
}

func mapAttachmentError(err error) (int, string) {
	switch {
	case errors.Is(err, errAttachmentTooLarge):
		return nethttp.StatusRequestEntityTooLarge, "attachment is too large"
	case errors.Is(err, errAttachmentStorageFull):
		return nethttp.StatusInsufficientStorage, "attachment storage limit reached"
	case errors.Is(err, errAttachmentUnsupported):
		return nethttp.StatusUnsupportedMediaType, "unsupported attachment type"
	case errors.Is(err, errAttachmentUnsafe):
		return nethttp.StatusBadRequest, "attachment failed security checks"
	case errors.Is(err, errAttachmentFieldLarge):
		return nethttp.StatusBadRequest, "multipart field is too large"
	case errors.Is(err, errAttachmentInvalid):
		return nethttp.StatusBadRequest, "invalid attachment"
	default:
		return nethttp.StatusInternalServerError, "failed to process attachment"
	}
}

func mapMultipartReadError(err error) (int, string) {
	if err == nil {
		return nethttp.StatusBadRequest, "invalid multipart payload"
	}
	lowered := strings.ToLower(err.Error())
	if strings.Contains(lowered, "request body too large") || strings.Contains(lowered, "http: request body too large") {
		return nethttp.StatusRequestEntityTooLarge, "request body too large"
	}
	return nethttp.StatusBadRequest, "invalid multipart payload"
}

func readMultipartField(part *multipart.Part, limit int64) (string, error) {
	if limit <= 0 {
		return "", errAttachmentFieldLarge
	}
	reader := io.LimitReader(part, limit+1)
	payload, err := io.ReadAll(reader)
	if err != nil {
		return "", errAttachmentInvalid
	}
	if int64(len(payload)) > limit {
		return "", errAttachmentFieldLarge
	}
	return strings.TrimSpace(string(payload)), nil
}

func writePartToFileWithLimit(dst *os.File, part *multipart.Part, maxBytes int64) ([]byte, int64, error) {
	if maxBytes <= 0 {
		return nil, 0, errAttachmentTooLarge
	}

	sniffBuf := make([]byte, 512)
	readBytes, err := io.ReadFull(part, sniffBuf)
	if err != nil && err != io.EOF && err != io.ErrUnexpectedEOF {
		return nil, 0, errAttachmentInvalid
	}
	sniff := append([]byte(nil), sniffBuf[:readBytes]...)
	if int64(readBytes) > maxBytes {
		return nil, 0, errAttachmentTooLarge
	}
	if readBytes > 0 {
		if _, err := dst.Write(sniff); err != nil {
			return nil, 0, err
		}
	}

	restBytes, err := copyWithLimit(dst, part, maxBytes-int64(readBytes))
	total := int64(readBytes) + restBytes
	if err != nil {
		return nil, total, err
	}
	if total <= 0 {
		return nil, 0, errAttachmentInvalid
	}
	return sniff, total, nil
}

func copyWithLimit(dst io.Writer, src io.Reader, limit int64) (int64, error) {
	if limit < 0 {
		return 0, errAttachmentTooLarge
	}
	lr := &io.LimitedReader{R: src, N: limit + 1}
	written, err := io.Copy(dst, lr)
	if err != nil {
		return written, err
	}
	if written > limit {
		return written, errAttachmentTooLarge
	}
	return written, nil
}

func sanitizeUploadFileName(raw string) (string, string, error) {
	base := strings.TrimSpace(filepath.Base(raw))
	base = strings.ReplaceAll(base, "\x00", "")
	if base == "" || base == "." || base == string(os.PathSeparator) {
		return "", "", errAttachmentInvalid
	}
	if utf8.RuneCountInString(base) > maxAttachmentNameRunes {
		return "", "", errAttachmentInvalid
	}
	if strings.Contains(base, "/") || strings.Contains(base, `\`) || hasInvalidControlChars(base) {
		return "", "", errAttachmentInvalid
	}

	ext := strings.ToLower(filepath.Ext(base))
	if ext == "" {
		return "", "", errAttachmentUnsupported
	}
	if _, bad := executableExtensions[ext]; bad {
		return "", "", errAttachmentUnsafe
	}

	nameWithoutExt := strings.TrimSuffix(base, filepath.Ext(base))
	loweredBase := strings.ToLower(nameWithoutExt)
	for badExt := range executableExtensions {
		if strings.HasSuffix(loweredBase, badExt) {
			return "", "", errAttachmentUnsafe
		}
	}

	safeBase := fileNameSafePattern.ReplaceAllString(nameWithoutExt, "_")
	safeBase = strings.Trim(safeBase, " ._-")
	if safeBase == "" {
		safeBase = "file"
	}
	if utf8.RuneCountInString(safeBase) > maxAttachmentBaseNameRunes {
		runes := []rune(safeBase)
		safeBase = string(runes[:maxAttachmentBaseNameRunes])
	}
	safeName := safeBase + ext
	return safeName, ext, nil
}

func validateAttachmentFile(path string, size int64, sniff []byte, ext string) (domain.AttachmentKind, string, error) {
	if size <= 0 || len(sniff) == 0 {
		return "", "", errAttachmentInvalid
	}
	if isExecutableMagic(sniff) {
		return "", "", errAttachmentUnsafe
	}

	switch ext {
	case ".jpg", ".jpeg":
		if !isJPEG(sniff) {
			return "", "", errAttachmentUnsupported
		}
		return domain.AttachmentKindImage, "image/jpeg", nil
	case ".png":
		if !isPNG(sniff) {
			return "", "", errAttachmentUnsupported
		}
		return domain.AttachmentKindImage, "image/png", nil
	case ".gif":
		if !isGIF(sniff) {
			return "", "", errAttachmentUnsupported
		}
		return domain.AttachmentKindImage, "image/gif", nil
	case ".webp":
		if !isWEBP(sniff) {
			return "", "", errAttachmentUnsupported
		}
		return domain.AttachmentKindImage, "image/webp", nil
	case ".pdf":
		if !isPDF(sniff) {
			return "", "", errAttachmentUnsupported
		}
		if err := validatePDF(path); err != nil {
			return "", "", err
		}
		return domain.AttachmentKindFile, "application/pdf", nil
	case ".txt", ".md", ".csv":
		if err := validateTextDocument(path); err != nil {
			return "", "", err
		}
		return domain.AttachmentKindFile, "text/plain", nil
	case ".json":
		if err := validateJSONDocument(path); err != nil {
			return "", "", err
		}
		return domain.AttachmentKindFile, "application/json", nil
	case ".zip":
		if !isZip(sniff) {
			return "", "", errAttachmentUnsupported
		}
		if err := validateZipArchive(path, size); err != nil {
			return "", "", err
		}
		return domain.AttachmentKindFile, "application/zip", nil
	default:
		return "", "", errAttachmentUnsupported
	}
}

func validateTextDocument(path string) error {
	payload, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if bytes.Contains(payload, []byte{0}) {
		return errAttachmentUnsafe
	}
	if !utf8.Valid(payload) {
		return errAttachmentInvalid
	}
	lowered := bytes.ToLower(payload)
	if suspiciousTextPattern.Match(lowered) {
		return errAttachmentUnsafe
	}
	return nil
}

func validateJSONDocument(path string) error {
	payload, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if bytes.Contains(payload, []byte{0}) {
		return errAttachmentUnsafe
	}
	if !json.Valid(payload) {
		return errAttachmentInvalid
	}
	lowered := bytes.ToLower(payload)
	if suspiciousTextPattern.Match(lowered) {
		return errAttachmentUnsafe
	}
	return nil
}

func validatePDF(path string) error {
	payload, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	lowered := bytes.ToLower(payload)
	if bytes.Contains(lowered, []byte("/javascript")) ||
		bytes.Contains(lowered, []byte("/js")) ||
		bytes.Contains(lowered, []byte("/launch")) ||
		bytes.Contains(lowered, []byte("/embeddedfile")) ||
		bytes.Contains(lowered, []byte("/richmedia")) ||
		bytes.Contains(lowered, []byte("/openaction")) ||
		bytes.Contains(lowered, []byte("/aa")) {
		return errAttachmentUnsafe
	}
	return nil
}

func validateZipArchive(path string, size int64) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	reader, err := zip.NewReader(file, size)
	if err != nil {
		return errAttachmentInvalid
	}
	if len(reader.File) == 0 || len(reader.File) > maxZipEntries {
		return errAttachmentUnsafe
	}

	var totalUncompressed uint64
	for _, entry := range reader.File {
		if entry.Flags&0x1 != 0 {
			return errAttachmentUnsafe
		}
		if entry.Mode()&os.ModeSymlink != 0 {
			return errAttachmentUnsafe
		}
		if !isSafeZipEntryName(entry.Name) {
			return errAttachmentUnsafe
		}
		ext := strings.ToLower(filepath.Ext(entry.Name))
		if _, bad := executableExtensions[ext]; bad {
			return errAttachmentUnsafe
		}
		if _, nested := nestedArchiveExtensions[ext]; nested {
			return errAttachmentUnsafe
		}
		if entry.UncompressedSize64 > 0 {
			totalUncompressed += entry.UncompressedSize64
			if totalUncompressed > maxZipTotalUncompressedBytes {
				return errAttachmentTooLarge
			}
			if entry.CompressedSize64 == 0 {
				return errAttachmentUnsafe
			}
			if entry.UncompressedSize64 > entry.CompressedSize64*maxZipCompressionRatio {
				return errAttachmentUnsafe
			}
		}
	}
	return nil
}

func isSafeZipEntryName(name string) bool {
	if name == "" {
		return false
	}
	clean := filepath.Clean(name)
	if clean == "." || strings.HasPrefix(clean, "..") || strings.Contains(clean, "../") || strings.Contains(clean, `..\`) {
		return false
	}
	if strings.HasPrefix(clean, "/") || strings.HasPrefix(clean, `\`) || strings.Contains(clean, ":") {
		return false
	}
	return true
}

func fileSHA256(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()

	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", err
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}

func sanitizeDownloadName(name string) string {
	clean := strings.TrimSpace(name)
	clean = strings.ReplaceAll(clean, "\"", "")
	clean = strings.ReplaceAll(clean, "\n", "")
	clean = strings.ReplaceAll(clean, "\r", "")
	clean = fileNameSafePattern.ReplaceAllString(clean, "_")
	clean = strings.Trim(clean, " ._-")
	if clean == "" {
		return "attachment.bin"
	}
	return clean
}

func extractOriginalFileName(storageName string) string {
	parts := strings.SplitN(storageName, "_", 2)
	if len(parts) == 2 && strings.TrimSpace(parts[1]) != "" {
		return parts[1]
	}
	return storageName
}

func isJPEG(sniff []byte) bool {
	return len(sniff) >= 3 && sniff[0] == 0xFF && sniff[1] == 0xD8 && sniff[2] == 0xFF
}

func isPNG(sniff []byte) bool {
	return len(sniff) >= 8 && bytes.Equal(sniff[:8], []byte{0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A})
}

func isGIF(sniff []byte) bool {
	return len(sniff) >= 6 && (bytes.Equal(sniff[:6], []byte("GIF87a")) || bytes.Equal(sniff[:6], []byte("GIF89a")))
}

func isWEBP(sniff []byte) bool {
	return len(sniff) >= 12 && bytes.Equal(sniff[:4], []byte("RIFF")) && bytes.Equal(sniff[8:12], []byte("WEBP"))
}

func isPDF(sniff []byte) bool {
	return len(sniff) >= 5 && bytes.Equal(sniff[:5], []byte("%PDF-"))
}

func isZip(sniff []byte) bool {
	return len(sniff) >= 4 && (bytes.Equal(sniff[:4], []byte{'P', 'K', 0x03, 0x04}) ||
		bytes.Equal(sniff[:4], []byte{'P', 'K', 0x05, 0x06}) ||
		bytes.Equal(sniff[:4], []byte{'P', 'K', 0x07, 0x08}))
}

func isExecutableMagic(sniff []byte) bool {
	if len(sniff) >= 2 && bytes.Equal(sniff[:2], []byte{'M', 'Z'}) {
		return true
	}
	if len(sniff) >= 4 && bytes.Equal(sniff[:4], []byte{0x7F, 'E', 'L', 'F'}) {
		return true
	}
	if len(sniff) >= 4 {
		switch string(sniff[:4]) {
		case "\xFE\xED\xFA\xCE", "\xFE\xED\xFA\xCF", "\xCE\xFA\xED\xFE", "\xCF\xFA\xED\xFE":
			return true
		}
	}
	return len(sniff) >= 2 && bytes.Equal(sniff[:2], []byte("#!"))
}

func hasInvalidControlChars(value string) bool {
	for _, char := range value {
		if char < 32 && char != '\n' && char != '\r' && char != '\t' {
			return true
		}
	}
	return false
}

func (s *Server) startAttachmentJanitor() {
	if s == nil || s.attachmentPruneInterval <= 0 {
		return
	}
	if s.attachmentJanitorStop != nil {
		return
	}
	stopCh := make(chan struct{})
	doneCh := make(chan struct{})
	s.attachmentJanitorStop = stopCh
	s.attachmentJanitorDone = doneCh

	go func() {
		defer close(doneCh)
		_ = s.runAttachmentMaintenance("startup", "")

		ticker := time.NewTicker(s.attachmentPruneInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				_ = s.runAttachmentMaintenance("scheduled", "")
			case <-stopCh:
				return
			}
		}
	}()
}

func (s *Server) stopAttachmentJanitor() {
	if s == nil || s.attachmentJanitorStop == nil {
		return
	}
	close(s.attachmentJanitorStop)
	<-s.attachmentJanitorDone
	s.attachmentJanitorStop = nil
	s.attachmentJanitorDone = nil
}

func (s *Server) runAttachmentMaintenance(reason string, preservePath string) error {
	if s == nil {
		return nil
	}
	if s.attachmentRetention <= 0 && s.attachmentMaxStorageBytes <= 0 {
		return nil
	}

	s.attachmentMaintenanceMu.Lock()
	defer s.attachmentMaintenanceMu.Unlock()

	result, err := s.pruneAttachmentStorageLocked(time.Now().UTC(), preservePath)
	if err != nil {
		s.log.Warn().
			Err(err).
			Str("reason", reason).
			Int64("storage_limit_bytes", s.attachmentMaxStorageBytes).
			Int64("storage_used_bytes", result.totalBytes).
			Msg("attachment storage maintenance failed")
		return err
	}
	if result.removedFiles > 0 {
		s.log.Info().
			Str("reason", reason).
			Int("removed_files", result.removedFiles).
			Int64("removed_bytes", result.removedBytes).
			Int64("storage_used_bytes", result.totalBytes).
			Msg("attachment storage cleanup completed")
	}
	return nil
}

func (s *Server) pruneAttachmentStorageLocked(now time.Time, preservePath string) (attachmentMaintenanceResult, error) {
	result := attachmentMaintenanceResult{}
	files, totalBytes, err := scanAttachmentFiles(s.attachmentStorageDir)
	if err != nil {
		return result, err
	}
	result.totalBytes = totalBytes

	preserved := ""
	if strings.TrimSpace(preservePath) != "" {
		preserved = filepath.Clean(preservePath)
	}
	activeFiles := make([]storedAttachmentFile, 0, len(files))
	retentionCutoff := time.Time{}
	if s.attachmentRetention > 0 {
		retentionCutoff = now.Add(-s.attachmentRetention)
	}

	for _, item := range files {
		if preserved != "" && sameCleanPath(item.path, preserved) {
			activeFiles = append(activeFiles, item)
			continue
		}

		isStaleIncoming := strings.HasPrefix(filepath.Base(item.path), ".incoming-") && now.Sub(item.modTime) > staleIncomingFileTTL
		isExpired := !retentionCutoff.IsZero() && item.modTime.Before(retentionCutoff)
		if isStaleIncoming || isExpired {
			if removeAttachmentFile(item.path) {
				totalBytes -= item.size
				result.removedBytes += item.size
				result.removedFiles++
				continue
			}
		}

		activeFiles = append(activeFiles, item)
	}

	if s.attachmentMaxStorageBytes > 0 && totalBytes > s.attachmentMaxStorageBytes {
		sort.Slice(activeFiles, func(i, j int) bool {
			return activeFiles[i].modTime.Before(activeFiles[j].modTime)
		})

		for _, item := range activeFiles {
			if totalBytes <= s.attachmentMaxStorageBytes {
				break
			}
			if preserved != "" && sameCleanPath(item.path, preserved) {
				continue
			}
			if removeAttachmentFile(item.path) {
				totalBytes -= item.size
				result.removedBytes += item.size
				result.removedFiles++
			}
		}
		if totalBytes > s.attachmentMaxStorageBytes {
			result.totalBytes = totalBytes
			return result, errAttachmentStorageFull
		}
	}

	result.totalBytes = totalBytes
	return result, nil
}

func scanAttachmentFiles(root string) ([]storedAttachmentFile, int64, error) {
	root = filepath.Clean(strings.TrimSpace(root))
	if root == "" || root == "." {
		return nil, 0, errAttachmentInvalid
	}

	files := make([]storedAttachmentFile, 0, 128)
	var totalBytes int64
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			if errors.Is(walkErr, os.ErrNotExist) {
				return nil
			}
			return walkErr
		}
		if entry.IsDir() {
			return nil
		}
		info, infoErr := entry.Info()
		if infoErr != nil {
			if errors.Is(infoErr, os.ErrNotExist) {
				return nil
			}
			return infoErr
		}
		if !info.Mode().IsRegular() {
			return nil
		}
		size := info.Size()
		if size < 0 {
			size = 0
		}
		totalBytes += size
		files = append(files, storedAttachmentFile{
			path:    path,
			size:    size,
			modTime: info.ModTime(),
		})
		return nil
	})
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, 0, nil
		}
		return nil, 0, err
	}

	return files, totalBytes, nil
}

func removeAttachmentFile(path string) bool {
	err := os.Remove(path)
	if err == nil {
		return true
	}
	return errors.Is(err, os.ErrNotExist)
}

func sameCleanPath(left string, right string) bool {
	return filepath.Clean(left) == filepath.Clean(right)
}
