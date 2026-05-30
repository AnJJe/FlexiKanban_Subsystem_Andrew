package http 
 
import ( 
    "context" 
    "errors" 
    "net/http" 
    "net/url" 
    "testing" 
 
    projectservice "github.com/flexi-kanban/chat-service/internal/adapters/projectservice" 
    "github.com/flexi-kanban/chat-service/internal/domain" 
) 
 
type validatorMock struct { 
    claims *projectservice.TokenClaims 
    err error 
} 
 
func (m *validatorMock) ValidateChatToken(context.Context, string, string) (*projectservice.TokenClaims, error) { 
    return m.claims, m.err 
} 
 
func newAuthRequest() *http.Request { 
    req := &http.Request{Header: make(http.Header)} 
    req.URL = &url.URL{} 
    return req 
} 
 
func TestExtractChatTokenPriority(t *testing.T) { 
    req := newAuthRequest() 
    q := req.URL.Query() 
    q.Set("token", "query-token") 
    req.URL.RawQuery = q.Encode() 
    req.Header.Set("X-Chat-Token", "header-token") 
    req.Header.Set("Authorization", "Bearer bearer-token") 
    if extractChatToken(req) != "query-token" { 
        t.Fatal("expected query token priority") 
    } 
    req.URL.RawQuery = "" 
    if extractChatToken(req) != "header-token" { 
        t.Fatal("expected x-chat-token fallback") 
    } 
}
 
func TestAuthorizeInternal(t *testing.T) { 
    req := newAuthRequest() 
    srv := &Server{internalToken: "secret"} 
    if srv.authorizeInternal(req) { 
        t.Fatal("expected unauthorized without token") 
    } 
    req.Header.Set("X-Internal-Token", "secret") 
    if !srv.authorizeInternal(req) { 
        t.Fatal("expected internal authorization") 
    } 
} 
 
func TestValidateChatTokenMapsErrorsAndChecksClaims(t *testing.T) { 
    req := newAuthRequest() 
    req.Header.Set("X-Chat-Token", "t") 
    req.Header.Set("Origin", "https://example.com") 
 
    srv := &Server{validator: &validatorMock{err: projectservice.ErrForbidden}} 
    _, status, err := srv.validateChatToken(req, domain.ChatTypeTask, "chat") 
    if !errors.Is(err, projectservice.ErrForbidden) { 
        t.Fatal("expected forbidden error") 
    } 
    if status != http.StatusForbidden { 
        t.Fatal("expected forbidden status") 
    } 
 
    claims := &projectservice.TokenClaims{Scope: "chat", ChatID: "chat", ChatType: "task", UserID: "u1"} 
    srv = &Server{validator: &validatorMock{claims: claims}} 
    got, status, err := srv.validateChatToken(req, domain.ChatTypeTask, "chat") 
    if err != nil { 
        t.Fatal(err) 
    } 
    if status != http.StatusOK { 
        t.Fatal("expected ok status") 
    } 
    if got == nil { 
        t.Fatal("expected claims") 
    } 
} 
 
func TestOriginHelpers(t *testing.T) { 
    origins := normalizeOrigins([]string{"  https://a  ", "", "https://b"}) 
    if len(origins) != 2 { 
        t.Fatal("expected two normalized origins") 
    } 
    if !originAllowed("https://a", "localhost", []string{"https://a"}, false) { 
        t.Fatal("expected allowed origin from list") 
    } 
    if originAllowed("https://b", "localhost", []string{"https://a"}, false) { 
        t.Fatal("expected blocked origin") 
    } 
    if !originAllowed("https://x", "localhost", nil, true) { 
        t.Fatal("allow-all should allow any origin") 
    } 
} 
 
func TestAllMessagesModerated(t *testing.T) { 
    moderated := "safe" 
    messages := []domain.Message{{Content: "hello", ModeratedContent: &moderated}, {Content: ""}} 
    if !allMessagesModerated(messages) { 
        t.Fatal("expected moderated list") 
    } 
    messages = []domain.Message{{Content: "hello"}} 
    if allMessagesModerated(messages) { 
        t.Fatal("expected unmoderated list") 
    } 
}
