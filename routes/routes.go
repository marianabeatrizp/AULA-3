package routes
import("book-api/handlers";"github.com/gorilla/mux")
func RegisterRoutes(r *mux.Router){r.HandleFunc("/books/search",handlers.HandleSearch).Methods("GET")}
