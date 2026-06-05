package controller

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"myapp/model"
	"myapp/utils/httpResp"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"
)

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func setCookie(w http.ResponseWriter, name, value string, expires time.Time) {
	http.SetCookie(w, &http.Cookie{Name: name, Value: value, Expires: expires, Path: "/"})
}

func Register(w http.ResponseWriter, r *http.Request) {
	var u model.User
	if err := json.NewDecoder(r.Body).Decode(&u); err != nil {
		httpResp.RespondWithError(w, http.StatusBadRequest, "Invalid JSON body")
		return
	}
	defer r.Body.Close()
	if u.FirstName == "" || u.Email == "" || u.Password == "" || u.Role == "" {
		httpResp.RespondWithError(w, http.StatusBadRequest, "First name, email, password and role are required")
		return
	}
	if u.Role != "student" && u.Role != "staff" {
		httpResp.RespondWithError(w, http.StatusBadRequest, "Role must be student or staff")
		return
	}
	if err := u.Create(); err != nil {
		httpResp.RespondWithError(w, http.StatusBadRequest, "Email already exists: "+err.Error())
		return
	}
	u.Password = ""
	httpResp.RespondWithJSON(w, http.StatusCreated, map[string]interface{}{
		"status": "registered", "id": u.ID, "role": u.Role,
	})
}

func Login(w http.ResponseWriter, r *http.Request) {
	var creds loginRequest
	if err := json.NewDecoder(r.Body).Decode(&creds); err != nil {
		httpResp.RespondWithError(w, http.StatusBadRequest, "Invalid JSON body")
		return
	}
	defer r.Body.Close()
	var u model.User
	u.Email = creds.Email
	if err := u.GetByEmail(); err != nil {
		if err == sql.ErrNoRows {
			httpResp.RespondWithError(w, http.StatusUnauthorized, "Credentials do not match")
		} else {
			httpResp.RespondWithError(w, http.StatusInternalServerError, err.Error())
		}
		return
	}
	if !u.CheckPassword(creds.Password) {
		httpResp.RespondWithError(w, http.StatusUnauthorized, "Credentials do not match")
		return
	}
	exp := time.Now().Add(24 * time.Hour)
	setCookie(w, "session_token", fmt.Sprintf("%d", u.ID), exp)
	setCookie(w, "session_email", u.Email, exp)
	setCookie(w, "session_role", u.Role, exp)
	setCookie(w, "session_name", u.FirstName+" "+u.LastName, exp)
	httpResp.RespondWithJSON(w, http.StatusOK, map[string]interface{}{
		"status": "login successful",
		"id":     u.ID, "fname": u.FirstName, "lname": u.LastName,
		"role": u.Role, "email": u.Email, "profile_pic": u.ProfilePic,
	})
}

func Logout(w http.ResponseWriter, r *http.Request) {
	for _, n := range []string{"session_token", "session_email", "session_role", "session_name"} {
		http.SetCookie(w, &http.Cookie{Name: n, Value: "", MaxAge: -1, Path: "/"})
	}
	httpResp.RespondWithJSON(w, http.StatusOK, map[string]string{"status": "logged out"})
}

func Session(w http.ResponseWriter, r *http.Request) {
	emailC, err := r.Cookie("session_email")
	if err != nil || emailC.Value == "" {
		httpResp.RespondWithError(w, http.StatusUnauthorized, "No active session")
		return
	}
	resp := map[string]string{"email": emailC.Value}
	if c, e := r.Cookie("session_role"); e == nil  { resp["role"] = c.Value }
	if c, e := r.Cookie("session_name"); e == nil  { resp["name"] = c.Value }
	if c, e := r.Cookie("session_token"); e == nil { resp["id"] = c.Value }
	httpResp.RespondWithJSON(w, http.StatusOK, resp)
}

func GetProfile(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(mux.Vars(r)["id"], 10, 64)
	if err != nil {
		httpResp.RespondWithError(w, http.StatusBadRequest, "Invalid user ID")
		return
	}
	u := model.User{ID: id}
	if err := u.GetByID(); err != nil {
		if err == sql.ErrNoRows {
			httpResp.RespondWithError(w, http.StatusNotFound, "User not found")
		} else {
			httpResp.RespondWithError(w, http.StatusInternalServerError, err.Error())
		}
		return
	}
	u.Password = ""
	httpResp.RespondWithJSON(w, http.StatusOK, u)
}

func UpdateProfile(w http.ResponseWriter, r *http.Request) {
	idStr := mux.Vars(r)["id"]
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		httpResp.RespondWithError(w, http.StatusBadRequest, "Invalid user ID")
		return
	}
	tokenC, _ := r.Cookie("session_token")
	if tokenC == nil || tokenC.Value != idStr {
		httpResp.RespondWithError(w, http.StatusForbidden, "You can only edit your own profile")
		return
	}
	var u model.User
	if err := json.NewDecoder(r.Body).Decode(&u); err != nil {
		httpResp.RespondWithError(w, http.StatusBadRequest, "Invalid JSON body")
		return
	}
	defer r.Body.Close()
	u.ID = id
	if err := u.UpdateProfile(); err != nil {
		httpResp.RespondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}
	httpResp.RespondWithJSON(w, http.StatusOK, map[string]string{"status": "profile updated"})
}

func UpdateProfilePic(w http.ResponseWriter, r *http.Request) {
	idStr := mux.Vars(r)["id"]
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		httpResp.RespondWithError(w, http.StatusBadRequest, "Invalid user ID")
		return
	}
	tokenC, _ := r.Cookie("session_token")
	if tokenC == nil || tokenC.Value != idStr {
		httpResp.RespondWithError(w, http.StatusForbidden, "You can only edit your own profile")
		return
	}
	var body struct {
		Image string `json:"image"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Image == "" {
		httpResp.RespondWithError(w, http.StatusBadRequest, "image field is required")
		return
	}
	if len(body.Image) > 2_800_000 {
		httpResp.RespondWithError(w, http.StatusRequestEntityTooLarge, "Image too large. Max 2MB.")
		return
	}
	u := model.User{ID: id}
	if err := u.UpdateProfilePic(body.Image); err != nil {
		httpResp.RespondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}
	httpResp.RespondWithJSON(w, http.StatusOK, map[string]string{
		"status": "profile picture updated",
		"image":  body.Image,
	})
}

func GetAllStaff(w http.ResponseWriter, r *http.Request) {
	staff, err := model.GetAllStaff()
	if err != nil {
		httpResp.RespondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}
	httpResp.RespondWithJSON(w, http.StatusOK, staff)
}
