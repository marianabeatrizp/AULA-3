package handlers
import("io";"net/http";"net/url")
func HandleSearch(w http.ResponseWriter,r *http.Request){q:=r.URL.Query().Get("q");if q==""{http.Error(w,"Parâmetro q é obrigatório",400);return};resp,err:=http.Get("https://www.googleapis.com/books/v1/volumes?q="+url.QueryEscape(q));if err!=nil{return};defer resp.Body.Close();b,_:=io.ReadAll(resp.Body);w.Header().Set("Content-Type","application/json");w.Write(b)}
