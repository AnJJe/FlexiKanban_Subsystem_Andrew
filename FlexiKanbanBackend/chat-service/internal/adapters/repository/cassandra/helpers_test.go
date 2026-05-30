package cassandra 
 
import ( 
    "testing" 
 
    "github.com/flexi-kanban/chat-service/internal/domain" 
) 
 
func TestMapAndMembersHelpers(t *testing.T) { 
    list := mapToList(map[string]string{"a": "b"}) 
    if len(list) != 1 { t.Fatal("expected one list item") } 
    restored := listToMap(list) 
    if restored["a"] != "b" { t.Fatal("expected map conversion") } 
    members := []domain.Member{{UserID: "u1", Role: "owner"}} 
    jsonList, err := membersToJSONList(members) 
    if err != nil { t.Fatal(err) } 
    decoded, err := membersFromJSONList(jsonList) 
    if err != nil { t.Fatal(err) } 
    if len(decoded) != 1 { t.Fatal("expected one decoded member") } 
} 
 
func TestPagingTokenHelpers(t *testing.T) { 
    token := encodePagingToken([]byte{1, 2, 3}) 
    if token == "" { t.Fatal("expected non-empty token") } 
    decoded, err := decodePagingToken(token) 
    if err != nil { t.Fatal(err) } 
    if len(decoded) != 3 { t.Fatal("expected decoded token bytes") } 
}
 
func TestMessageTableName(t *testing.T) { 
    table, err := messageTableName("ks", domain.ChatTypeTask) 
    if err != nil { t.Fatal(err) } 
    if table != "ks.task_chat_messages" { t.Fatal("unexpected task table name") } 
    _, err = messageTableName("ks", domain.ChatType("bad")) 
    if err == nil { t.Fatal("expected error for unknown type") } 
} 
 
func TestDecodeMessageContent(t *testing.T) { 
    modern := decodeMessageContent(`{"content":"hello","attachments":[{"id":"a1","kind":"file","file_name":"x","url":"u","content_type":"t","size_bytes":1,"sha256":"h"}]}`) 
    if modern.Content != "hello" { t.Fatal("expected modern content") } 
    if len(modern.Attachments) != 1 { t.Fatal("expected modern attachments") } 
    legacy := decodeMessageContent(`{"content":"legacy"}`) 
    if legacy.Content != "legacy" { t.Fatal("expected legacy content") } 
} 
 
func TestParseConsistencyAndTrimWhitespace(t *testing.T) { 
    consistency, err := parseConsistency("quorum") 
    if err != nil { t.Fatal(err) } 
    if consistency.String() == "" { t.Fatal("expected parsed consistency") } 
    _, err = parseConsistency("bad-level") 
    if err == nil { t.Fatal("expected invalid consistency error") } 
    compact := trimWhitespace("line1" + string([]byte{10}) + "    line2" + string([]byte{10})) 
    if compact != "line1 line2" { t.Fatal("expected compact cql") } 
}
