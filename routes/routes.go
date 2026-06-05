package routes

import (
	"log"
	"myapp/controller"
	"net/http"

	"github.com/gorilla/mux"
)

func servePage(file string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, file)
	}
}

func InitializeRoutes() {
	router := mux.NewRouter()

	// ── Static files ─────────────────────────────────────────
	router.PathPrefix("/static/").Handler(
		http.StripPrefix("/static/", http.FileServer(http.Dir("./frontend"))),
	)

	// ── HTML Pages ───────────────────────────────────────────
	router.HandleFunc("/", servePage("./frontend/index.html")).Methods("GET")
	router.HandleFunc("/login", servePage("./frontend/login.html")).Methods("GET")
	router.HandleFunc("/register", servePage("./frontend/register.html")).Methods("GET")
	router.HandleFunc("/student-dashboard", servePage("./frontend/student-dashboard.html")).Methods("GET")
	router.HandleFunc("/my-complaints", servePage("./frontend/my-complaints.html")).Methods("GET")
	router.HandleFunc("/submit-complaint", servePage("./frontend/submit-complaint.html")).Methods("GET")
	router.HandleFunc("/complaint-detail", servePage("./frontend/complaint-detail.html")).Methods("GET")
	router.HandleFunc("/staff-dashboard", servePage("./frontend/staff-dashboard.html")).Methods("GET")
	router.HandleFunc("/staff-complaint-detail", servePage("./frontend/staff-complaint-detail.html")).Methods("GET")
	router.HandleFunc("/profile", servePage("./frontend/profile.html")).Methods("GET")

	// ── Auth ─────────────────────────────────────────────────
	router.HandleFunc("/auth/register", controller.Register).Methods("POST")
	router.HandleFunc("/auth/login", controller.Login).Methods("POST")
	router.HandleFunc("/auth/logout", controller.Logout).Methods("POST")
	router.HandleFunc("/auth/session", controller.Session).Methods("GET")

	// ── Complaints ───────────────────────────────────────────
	router.HandleFunc("/complaints", controller.AuthMiddleware(controller.SubmitComplaint)).Methods("POST")
	router.HandleFunc("/complaints/mine", controller.AuthMiddleware(controller.GetMyComplaints)).Methods("GET")
	router.HandleFunc("/complaints", controller.AuthMiddleware(controller.GetAllComplaints)).Methods("GET")
	router.HandleFunc("/complaints/{id}", controller.AuthMiddleware(controller.GetComplaint)).Methods("GET")
	router.HandleFunc("/complaints/{id}", controller.StaffOnly(controller.UpdateComplaint)).Methods("PUT")
	router.HandleFunc("/complaints/{id}", controller.StaffOnly(controller.DeleteComplaint)).Methods("DELETE")

	// ── Stats ─────────────────────────────────────────────────
	router.HandleFunc("/stats/student", controller.AuthMiddleware(controller.GetStudentStats)).Methods("GET")
	router.HandleFunc("/stats/staff", controller.StaffOnly(controller.GetStaffStats)).Methods("GET")

	// ── Users / Profile ───────────────────────────────────────
	router.HandleFunc("/users/staff", controller.AuthMiddleware(controller.GetAllStaff)).Methods("GET")
	router.HandleFunc("/users/{id}", controller.AuthMiddleware(controller.GetProfile)).Methods("GET")
	router.HandleFunc("/users/{id}", controller.AuthMiddleware(controller.UpdateProfile)).Methods("PUT")
	router.HandleFunc("/users/{id}/pic", controller.AuthMiddleware(controller.UpdateProfilePic)).Methods("POST")

	// ── CORS ─────────────────────────────────────────────────
	router.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			next.ServeHTTP(w, r)
		})
	})

	log.Println("Complaint Box running on :8080")
	log.Fatal(http.ListenAndServe(":8080", router))
}
