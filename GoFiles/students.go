package main

import (
	"context"
	"database/sql"
	"net/http"
	"strconv"
	"time"

	"github.com/lib/pq"
)

// List all students
func (app *application) listStudents(w http.ResponseWriter, r *http.Request) {
	query := `SELECT id, name, programme, year FROM students ORDER BY id`

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	rows, err := app.db.QueryContext(ctx, query)
	if err != nil {
		app.serverError(w, err)
		return
	}
	defer rows.Close()

	var students []Student
	for rows.Next() {
		var s Student
		rows.Scan(&s.ID, &s.Name, &s.Programme, &s.Year)
		students = append(students, s)
	}

	app.writeJSON(w, http.StatusOK, envelope{"students": students}, nil)
}

// Get single student
func (app *application) getStudent(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)

	query := `SELECT id, name, programme, year FROM students WHERE id=$1`

	var s Student
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	err := app.db.QueryRowContext(ctx, query, id).Scan(&s.ID, &s.Name, &s.Programme, &s.Year)
	if err != nil {
		if err == sql.ErrNoRows {
			app.notFound(w)
		} else {
			app.serverError(w, err)
		}
		return
	}

	app.writeJSON(w, http.StatusOK, envelope{"student": s}, nil)
}

// Create a new student
func (app *application) createStudent(w http.ResponseWriter, r *http.Request) {
	var input Student
	if err := app.readJSON(r, &input); err != nil {
		app.badRequest(w, err.Error())
		return
	}

	query := `INSERT INTO students (name, programme, year) VALUES ($1,$2,$3) RETURNING id`

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	var id int64
	if err := app.db.QueryRowContext(ctx, query, input.Name, input.Programme, input.Year).Scan(&id); err != nil {
		if pqErr, ok := err.(*pq.Error); ok && pqErr.Code == "23514" {
			app.badRequest(w, "Invalid year: must be between 1 and 4")
			return
		}
		app.serverError(w, err)
		return
	}

	input.ID = id
	app.writeJSON(w, http.StatusCreated, envelope{"student": input}, nil)
}

// Update a student
func (app *application) updateStudent(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)

	var input Student
	app.readJSON(r, &input)

	query := `UPDATE students SET name=$1, programme=$2, year=$3 WHERE id=$4`

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	res, err := app.db.ExecContext(ctx, query, input.Name, input.Programme, input.Year, id)
	if err != nil {
		app.serverError(w, err)
		return
	}

	rows, _ := res.RowsAffected()
	if rows == 0 {
		app.notFound(w)
		return
	}

	input.ID = id
	app.writeJSON(w, http.StatusOK, envelope{"student": input}, nil)
}

// Delete a student
func (app *application) deleteStudent(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)

	query := `DELETE FROM students WHERE id=$1`

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	res, err := app.db.ExecContext(ctx, query, id)
	if err != nil {
		app.serverError(w, err)
		return
	}

	rows, _ := res.RowsAffected()
	if rows == 0 {
		app.notFound(w)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
