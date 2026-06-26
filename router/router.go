package router
import("book-api/routes";"github.com/gorilla/mux")
func NewRouter()*mux.Router{r:=mux.NewRouter();routes.RegisterRoutes(r);return r}
