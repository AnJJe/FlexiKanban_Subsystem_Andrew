package app 
 
import ( 
    "testing" 
    "time" 
 
    "github.com/flexi-kanban/chat-service/internal/domain" 
    chatv1 "github.com/flexi-kanban/chat-service/proto/gen/chat/v1" 
    "google.golang.org/protobuf/types/known/timestamppb" 
) 
 
func TestChatTypeRoundTrip(t *testing.T) { 
    cases := []domain.ChatType{domain.ChatTypeTask, domain.ChatTypeKanban, domain.ChatTypeProject, domain.ChatTypeUser} 
    for _, item := range cases { 
        protoType := ToProtoChatType(item) 
        restored, err := FromProtoChatType(protoType) 
        if err != nil { 
            t.Fatal(err) 
        } 
        if restored != item { 
            t.Fatal("round trip mismatch") 
        } 
    } 
    if ToProtoChatType(domain.ChatType("unknown")) != chatv1.ChatType_CHAT_TYPE_UNSPECIFIED { 
        t.Fatal("expected unspecified for unknown type") 
    } 
} 
 
func TestFromProtoMetadataNil(t *testing.T) { 
    _, err := FromProtoMetadata(nil) 
    if err == nil { 
        t.Fatal("expected error for nil metadata") 
    } 
}
 
func TestFromProtoMessageDecodesAttachments(t *testing.T) { 
    edited := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC) 
    msg := domain.Message{ 
        ID: "m1", 
        ChatID: "c1", 
        ChatType: domain.ChatTypeTask, 
        EditedAt: edited, 
        Content: "hello", 
        Attachments: []domain.MessageAttachment{{ID: "a1", Kind: domain.AttachmentKindFile, FileName: "doc.txt"}}, 
        Attributes: map[string]string{"source": "web"}, 
    } 
    protoMsg := ToProtoMessage(msg) 
    restored, err := FromProtoMessage(protoMsg) 
    if err != nil { 
        t.Fatal(err) 
    } 
    if restored.ID != msg.ID { 
        t.Fatal("id mismatch") 
    } 
    if len(restored.Attachments) != 1 { 
        t.Fatal("expected one attachment") 
    } 
    if restored.Attributes["source"] != "web" { 
        t.Fatal("expected source attribute") 
    } 
    if !restored.EditedAt.Equal(edited) { 
        t.Fatal("expected edited time from proto") 
    } 
} 
 
func TestFromProtoMessageFallbacks(t *testing.T) { 
    _, err := FromProtoMessage(nil) 
    if err == nil { 
        t.Fatal("expected error for nil message") 
    } 
    protoMsg := &chatv1.ChatMessage{ 
        MessageId: "m1", 
        ChatId: "c1", 
        ChatType: chatv1.ChatType_CHAT_TYPE_TASK, 
        Content: "x", 
        EditedAt: timestamppb.New(time.Now().UTC()), 
        Attributes: map[string]string{"chat.attachments.v1": "broken"}, 
    } 
    restored, decodeErr := FromProtoMessage(protoMsg) 
    if decodeErr != nil { 
        t.Fatal(decodeErr) 
    } 
    if len(restored.Attachments) != 0 { 
        t.Fatal("expected zero decoded attachments for broken payload") 
    } 
}
 
func TestAttachmentAttributesHelpers(t *testing.T) { 
    attrs := map[string]string{"k": "v", "chat.attachments.v1": "old"} 
    attachments := []domain.MessageAttachment{{ID: "a1", Kind: domain.AttachmentKindImage, FileName: "pic.png"}} 
    encoded := encodeAttachmentsToAttributes(attrs, attachments) 
    if encoded["k"] != "v" { 
        t.Fatal("expected custom attribute") 
    } 
    restoredAttachments, restoredAttrs := decodeAttachmentsFromAttributes(encoded) 
    if len(restoredAttachments) != 1 { 
        t.Fatal("expected one restored attachment") 
    } 
    if restoredAttrs["k"] != "v" { 
        t.Fatal("expected restored attrs without protocol key") 
    } 
    if restoredAttrs["chat.attachments.v1"] != "" { 
        t.Fatal("expected protocol key removed") 
    } 
}
