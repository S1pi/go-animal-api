package router

import (
	"animalapi/controllers"

	"github.com/gorilla/mux"
)

func Router() *mux.Router {
	r := mux.NewRouter()
	r.HandleFunc("/animals", controllers.GetAnimals).Methods("GET")
	r.HandleFunc("/animals/{id}", controllers.GetAnimal).Methods("GET")
	r.HandleFunc("/animals", controllers.CreateAnimal).Methods("POST")
	r.HandleFunc("/animals/{id}", controllers.UpdateAnimal).Methods("PUT")
	r.HandleFunc("/animals/{id}", controllers.DeleteAnimal).Methods("DELETE")
	return r
}
