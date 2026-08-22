package httpapi
import "testing"
func TestSmartHomePaginationRejectsNegative(t *testing.T){if _,err:=parseInt("-1",0);err==nil{t.Fatal("negative pagination accepted")}}
