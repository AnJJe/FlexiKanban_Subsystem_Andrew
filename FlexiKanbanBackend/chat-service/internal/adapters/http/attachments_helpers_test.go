package http 
 
import ( 
    "errors" 
    "net/http" 
    "testing" 
) 
 
func TestSanitizeUploadFileName(t *testing.T) { 
    safeName, ext, err := sanitizeUploadFileName("report 2026.json") 
    if err != nil { t.Fatal(err) } 
    if ext != ".json" { t.Fatal("expected json extension") } 
    if safeName == "" { t.Fatal("expected non-empty file name") } 
    _, _, err = sanitizeUploadFileName("virus.exe") 
    if !errors.Is(err, errAttachmentUnsafe) { t.Fatal("expected unsafe error") } 
} 
 
func TestParseMultipartAttributes(t *testing.T) { 
    attrs, err := parseMultipartAttributes(`{"a":"b"}`) 
    if err != nil { t.Fatal(err) } 
    if attrs["a"] != "b" { t.Fatal("expected parsed attribute") } 
    _, err = parseMultipartAttributes("{not json}") 
    if !errors.Is(err, errAttachmentInvalid) { t.Fatal("expected invalid attachment error") } 
} 
 
func TestAttachmentErrorMapping(t *testing.T) { 
    status, _ := mapAttachmentError(errAttachmentTooLarge) 
    if status != http.StatusRequestEntityTooLarge { t.Fatal("expected payload too large status") } 
    status, _ = mapAttachmentError(errAttachmentUnsupported) 
    if status != http.StatusUnsupportedMediaType { t.Fatal("expected unsupported media status") } 
} 
 
func TestNameAndPathHelpers(t *testing.T) { 
    if sanitizeDownloadName("  ../badname?.txt  ") == "" { t.Fatal("expected sanitized download name") } 
    if extractOriginalFileName("id_file.txt") != "file.txt" { t.Fatal("expected extracted original name") } 
    if !isSafeZipEntryName("a/b/c.txt") { t.Fatal("expected safe zip entry") } 
    if isSafeZipEntryName("../evil.txt") { t.Fatal("expected unsafe traversal path") } 
} 
 
func TestControlCharDetector(t *testing.T) { 
    if !hasInvalidControlChars(string([]byte{1})) { t.Fatal("expected invalid control char") } 
    if hasInvalidControlChars("ok line") { t.Fatal("expected normal text to pass") } 
}
