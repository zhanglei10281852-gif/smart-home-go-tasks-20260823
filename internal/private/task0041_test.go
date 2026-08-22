package private
import("testing";"github.com/zhanglei10281852-gif/smart-home-grid/internal/app")
func TestSmartHomeRequestIDRejectsControlCharacters(t *testing.T){if app.ValidateRequestID("request\nforge") == nil{t.Fatal("control character accepted in request id")}}
