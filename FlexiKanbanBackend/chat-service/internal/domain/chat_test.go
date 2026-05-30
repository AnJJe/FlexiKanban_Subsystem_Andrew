package domain 
 
import "testing" 
 
func TestChatTypeValidate(t *testing.T) { 
    valid := []ChatType{ChatTypeTask, ChatTypeKanban, ChatTypeProject, ChatTypeUser} 
    for _, item := range valid { 
        if err := item.Validate(); err != nil { 
            t.Fatal(err) 
        } 
    } 
    if ChatType("x").Validate() == nil { 
        t.Fatal("expected error for unknown type") 
    } 
}
