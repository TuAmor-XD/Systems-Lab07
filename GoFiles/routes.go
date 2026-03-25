package main

import "net/http"

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()

	// Students
	mux.HandleFunc("/students", app.students)     // GET/POST /students
	mux.HandleFunc("/students/{id}", app.student) // GET/PUT/DELETE /students/{id}

	// Courses
	mux.HandleFunc("/courses", app.courses)

	// Health
	mux.HandleFunc("/health", app.health)

	// Headers
	mux.HandleFunc("/headers", app.echoHeaders)

	return mux
}

func (app *application) students(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		app.listStudents(w, r)
	case http.MethodPost:
		app.createStudent(w, r)
	default:
		w.Header().Set("Allow", "GET, POST")
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (app *application) student(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		app.getStudent(w, r)
	case http.MethodPut:
		app.updateStudent(w, r)
	case http.MethodDelete:
		app.deleteStudent(w, r)
	default:
		w.Header().Set("Allow", "GET, PUT, DELETE")
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (app *application) courses(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		app.listCourses(w, r)
	case http.MethodPost:
		app.createCourse(w, r)
	default:
		w.Header().Set("Allow", "GET, POST")
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}
