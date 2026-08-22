package httpapi
import("net/http";"net/http/httptest";"testing")
func TestSmartHomeRequestIDPreserved(t *testing.T){h:=requestID(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){w.Header().Set("x-seen",r.Header.Get("x-request-id"));w.WriteHeader(204)}));req:=httptest.NewRequest("GET","/",nil);req.Header.Set("x-request-id","client-1234");w:=httptest.NewRecorder();h.ServeHTTP(w,req);if w.Header().Get("x-seen")!="client-1234"{t.Fatal("client request id overwritten")}}
