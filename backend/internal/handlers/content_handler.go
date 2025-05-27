package handlers

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/ffarham/personal-website/internal/models"
)

var (
	experienceContent = models.ExperienceContentGetter{}.GetContent()
	projectContent    = models.ProjectContentGetter{}.GetContent()
	educationContent  = models.EducationContentGetter{}.GetContent()
)

func ContentHandler(w http.ResponseWriter, r *http.Request) {
	content := map[string]models.Content{
		"experience": experienceContent,
		"project":    projectContent,
		"education":  educationContent,
	}

	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(content); err != nil {
		log.Printf("failed to encode content: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
}
