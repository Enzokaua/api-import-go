package controllers

import (
	"api-import-go/dtos"
	"api-import-go/repositories"
	"encoding/xml"
	"net/http"
	"strings"
)

var nextID = 1

func GetRegistry(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/xml")
	encoder := xml.NewEncoder(w)
	all, err := repositories.GetByAll()
	if err != nil {
		http.Error(w, "respositoriesError(): "+err.Error(), http.StatusBadRequest)
	}
	err = encoder.EncodeToken(xml.StartElement{Name: xml.Name{Local: "ListRegistration"}})
	if err != nil {
		http.Error(w, "parserEncodeTokenError(): <ListRegistation>", http.StatusBadRequest)
	}
	err = encoder.Encode(all)
	if err != nil {
		http.Error(w, "parserEncodeError(): encoder GET with registries...", http.StatusBadRequest)
	}
	err = encoder.EncodeToken(xml.EndElement{Name: xml.Name{Local: "ListRegistration"}})
	if err != nil {
		http.Error(w, "parserEncodeTokenError(): <ListRegistation>", http.StatusBadRequest)
	}
	err = encoder.Flush()
	if err != nil {
		http.Error(w, "parserEncodError(): encoder.Flush()", http.StatusBadRequest)
	}
}

func GetRegistryById(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/vehicles/")
	_, one := repositories.GetById(idStr)
	err := xml.NewEncoder(w).Encode(one)
	if err != nil {
		http.Error(w, "parserEncodError(): encoder.Flush()", http.StatusBadRequest)
	}
	return
}

func CreateRegistry(w http.ResponseWriter, r *http.Request) {
	var data dtos.RegistrationFormDto
	err := xml.NewDecoder(r.Body).Decode(&data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	err = repositories.InsertRegistry(data)
	if err != nil {
		http.Error(w, "respositoriesError(): "+err.Error(), http.StatusBadRequest)
	}
	w.Header().Set("Content-Type", "application/xml")
	err = xml.NewEncoder(w).Encode(&data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
	}
	nextID++
}

func UpdateRegistry(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/vehicles/")
	var registryUpdated dtos.RegistrationFormDto
	err := xml.NewDecoder(r.Body).Decode(&registryUpdated)
	if err != nil {
		return
	}
	err = repositories.UpdateRegistry(registryUpdated, idStr)
	if err != nil {
		http.Error(w, "respositoriesError(): "+err.Error(), http.StatusBadRequest)
	}
	w.Header().Set("Content-Type", "application/xml")
	err = xml.NewEncoder(w).Encode(registryUpdated)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
	}
	return
}

func DeleteRegistry(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/vehicles/")
	err := repositories.DeleteRegistry(idStr)
	if err != nil {
		http.Error(w, "respositoriesError(): "+err.Error(), http.StatusBadRequest)
	}
}
