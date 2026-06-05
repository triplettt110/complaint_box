package controller

import (
	"database/sql"
	"encoding/json"
	"myapp/model"
	"myapp/utils/httpResp"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

func parseID(s string) (int64, error) {
	return strconv.ParseInt(s, 10, 64)
}

// SubmitComplaint handles POST /complaints — student submits a new complaint
func SubmitComplaint(w http.ResponseWriter, r *http.Request) {
	var c model.Complaint
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		httpResp.RespondWithError(w, http.StatusBadRequest, "Invalid JSON body")
		return
	}
	defer r.Body.Close()

	if c.Title == "" || c.Description == "" || c.Category == "" || c.StudentID == 0 {
		httpResp.RespondWithError(w, http.StatusBadRequest, "Title, description, category and student_id are required")
		return
	}
	if c.Priority == "" {
		c.Priority = "Medium"
	}
	if err := c.Create(); err != nil {
		httpResp.RespondWithError(w, http.StatusBadRequest, err.Error())
		return
	}
	httpResp.RespondWithJSON(w, http.StatusCreated, map[string]interface{}{
		"status": "complaint submitted", "id": c.ID,
	})
}

// GetComplaint handles GET /complaints/{id}
func GetComplaint(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(mux.Vars(r)["id"])
	if err != nil {
		httpResp.RespondWithError(w, http.StatusBadRequest, "Invalid complaint ID")
		return
	}
	c := model.Complaint{ID: id}
	if err := c.Read(); err != nil {
		if err == sql.ErrNoRows {
			httpResp.RespondWithError(w, http.StatusNotFound, "Complaint not found")
		} else {
			httpResp.RespondWithError(w, http.StatusInternalServerError, err.Error())
		}
		return
	}
	httpResp.RespondWithJSON(w, http.StatusOK, c)
}

// GetAllComplaints handles GET /complaints — staff view with optional filters
func GetAllComplaints(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")
	category := r.URL.Query().Get("category")

	complaints, err := model.GetAllComplaints(status, category)
	if err != nil {
		httpResp.RespondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if complaints == nil {
		complaints = []model.Complaint{}
	}
	httpResp.RespondWithJSON(w, http.StatusOK, complaints)
}

// GetMyComplaints handles GET /complaints/mine?student_id={id} — student view
func GetMyComplaints(w http.ResponseWriter, r *http.Request) {
	sidStr := r.URL.Query().Get("student_id")
	sid, err := parseID(sidStr)
	if err != nil || sid == 0 {
		httpResp.RespondWithError(w, http.StatusBadRequest, "Valid student_id is required")
		return
	}
	complaints, err := model.GetComplaintsByStudent(sid)
	if err != nil {
		httpResp.RespondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if complaints == nil {
		complaints = []model.Complaint{}
	}
	httpResp.RespondWithJSON(w, http.StatusOK, complaints)
}

// UpdateComplaint handles PUT /complaints/{id} — staff updates status/assignment/notes
func UpdateComplaint(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(mux.Vars(r)["id"])
	if err != nil {
		httpResp.RespondWithError(w, http.StatusBadRequest, "Invalid complaint ID")
		return
	}
	var c model.Complaint
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		httpResp.RespondWithError(w, http.StatusBadRequest, "Invalid JSON body")
		return
	}
	defer r.Body.Close()
	c.ID = id

	if err := c.Update(); err != nil {
		if err == sql.ErrNoRows {
			httpResp.RespondWithError(w, http.StatusNotFound, "Complaint not found")
		} else {
			httpResp.RespondWithError(w, http.StatusInternalServerError, err.Error())
		}
		return
	}
	httpResp.RespondWithJSON(w, http.StatusOK, map[string]string{"status": "complaint updated"})
}

// DeleteComplaint handles DELETE /complaints/{id}
func DeleteComplaint(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(mux.Vars(r)["id"])
	if err != nil {
		httpResp.RespondWithError(w, http.StatusBadRequest, "Invalid complaint ID")
		return
	}
	c := model.Complaint{ID: id}
	if err := c.Delete(); err != nil {
		httpResp.RespondWithError(w, http.StatusBadRequest, err.Error())
		return
	}
	httpResp.RespondWithJSON(w, http.StatusOK, map[string]string{"status": "complaint deleted"})
}

// GetStudentStats handles GET /stats/student?student_id={id}
func GetStudentStats(w http.ResponseWriter, r *http.Request) {
	sidStr := r.URL.Query().Get("student_id")
	sid, err := parseID(sidStr)
	if err != nil || sid == 0 {
		httpResp.RespondWithError(w, http.StatusBadRequest, "Valid student_id required")
		return
	}
	stats, err := model.GetStatsByStudent(sid)
	if err != nil {
		httpResp.RespondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}
	httpResp.RespondWithJSON(w, http.StatusOK, stats)
}

// GetStaffStats handles GET /stats/staff
func GetStaffStats(w http.ResponseWriter, r *http.Request) {
	stats, err := model.GetStatsAll()
	if err != nil {
		httpResp.RespondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}
	httpResp.RespondWithJSON(w, http.StatusOK, stats)
}
