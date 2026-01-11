package routes
import (
	"github.com/gorilla/mux"
	"github.com/Prakharpandey007/go-bookstore/pkg/controllers"
)

var RegisterBookStoreRoutes=func(router *mux.Router){
     router.HandleFunc("/book/",controllers.CreateBook).Methods("POST")
	 router.HandleFunc("/book/",controllers.GetBook).Methods("Get")
	 router.HandleFunc("/book/{bookId}",controllers.GetBookById).Methods("Put")
	 router.HandleFunc("/book/{bookId}",controllers.DeleteBook).Methods("Delete")

}
