package models

type User struct {
	ID   int
	Name string
	Age  int
}

type ReqUser struct {
	Name string
	Age  int
}
