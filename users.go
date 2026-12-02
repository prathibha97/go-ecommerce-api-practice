package main

type User struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type CreateUserRequest struct {
	Name string `json:"name"`
}

var users = map[string]User{
	"f42155df-4419-41a3-a343-64f0af0ec6ef": {
		ID:   "a15c2679-6eb1-42f1-a720-6b0dc6f44d4c",
		Name: "James",
	},
	"08d2635d-2a37-484b-b3fa-fd067162a589": {
		ID:   "afcfa72e-eebf-4bb9-9450-493429120712",
		Name: "Sam",
	},
}
