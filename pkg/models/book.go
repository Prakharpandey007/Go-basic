package models
 import(
	"github.com/jinzhu/gorm"
 )
 var db *gorm.DB 
 type Book struct{
	gorm.Model
	Name string `gorm:"column:name" json:"Name"`
    Author string `json:"Author"`
	Publication string `json:"Publication"`


 }
//  func init(){
// 	config.Connect()
// 	db=config.GetDB()
// 	db.AutoMigrate(&Book{})
//  }
func SetDB(database *gorm.DB) {
	db = database
}

 func (b *Book) CreateBook() *Book{
  db.Create(b)
	return b
 } 

func GetAllBooks() []Book{
   var Books []Book
   db.Find(&Books)
   return Books
}
func GetBookById(Id int64)(*Book ,*gorm.DB){
	var getBook Book 
	db:=db.Where("ID=?",Id).Find(&getBook)
	return &getBook,db
}
func DeleteBook(ID int64) Book{
	var book Book
	db.Where("ID=?",ID).Delete(book)
	return book 
}
