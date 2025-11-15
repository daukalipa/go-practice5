package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	_ "github.com/lib/pq"
)

type Movie struct {
	ID         int    `json:"id"`
	Title      string `json:"title"`
	Year       int    `json:"year"`
	ActorCount int    `json:"actor_count"`
}

var db *sql.DB

func main() {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL is required (e.g. postgres://user:pass@host:5432/dbname?sslmode=disable)")
	}

	var err error
	// Open DB (driver will not connect until first use)
	db, err = sql.Open("postgres", dsn)
	if err != nil {
		log.Fatalf("sql.Open: %v", err)
	}
	// set small connection limits for container dev
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(time.Minute * 5)

	// Ping with timeout to ensure DB is ready
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		log.Fatalf("db ping failed: %v", err)
	}

	http.HandleFunc("/movies", getMoviesHandler)
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}

func getMoviesHandler(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	// Parse optional params
	var (
		yearMin, yearMax int
		limit, offset    int
		err              error
	)

	if s := q.Get("year_min"); s != "" {
		yearMin, err = strconv.Atoi(s)
		if err != nil {
			http.Error(w, "invalid year_min", http.StatusBadRequest)
			return
		}
	}

	if s := q.Get("year_max"); s != "" {
		yearMax, err = strconv.Atoi(s)
		if err != nil {
			http.Error(w, "invalid year_max", http.StatusBadRequest)
			return
		}
	}

	// defaults
	limit = 100
	offset = 0
	if s := q.Get("limit"); s != "" {
		limit, err = strconv.Atoi(s)
		if err != nil || limit < 0 {
			http.Error(w, "invalid limit", http.StatusBadRequest)
			return
		}
		if limit > 1000 {
			limit = 1000
		}
	}
	if s := q.Get("offset"); s != "" {
		offset, err = strconv.Atoi(s)
		if err != nil || offset < 0 {
			http.Error(w, "invalid offset", http.StatusBadRequest)
			return
		}
	}

	// Build SQL and args
	args := []interface{}{}
	where := []string{}

	if q.Get("year_min") != "" {
		args = append(args, yearMin)
		where = append(where, fmt.Sprintf("m.year >= $%d", len(args)))
	}
	if q.Get("year_max") != "" {
		args = append(args, yearMax)
		where = append(where, fmt.Sprintf("m.year <= $%d", len(args)))
	}

	var sb strings.Builder
	sb.WriteString(`
SELECT m.id, m.title, m.year, COALESCE(a.actor_count,0) AS actor_count
FROM movies m
LEFT JOIN (
  SELECT movie_id, COUNT(*) AS actor_count
  FROM actors
  GROUP BY movie_id
) a ON a.movie_id = m.id
`)

	if len(where) > 0 {
		sb.WriteString("WHERE ")
		sb.WriteString(strings.Join(where, " AND "))
		sb.WriteString("\n")
	}

	sb.WriteString("ORDER BY m.year DESC\n")

	args = append(args, limit)
	sb.WriteString(fmt.Sprintf("LIMIT $%d\n", len(args)))
	args = append(args, offset)
	sb.WriteString(fmt.Sprintf("OFFSET $%d", len(args)))

	query := sb.String()

	// Use context with timeout for the query
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	start := time.Now()
	rows, err := db.QueryContext(ctx, query, args...)
	duration := time.Since(start)
	// log (server stdout)
	log.Printf("DB query took %s, query=%q, args=%v", duration, query, args)

	// set header with query time in milliseconds
	w.Header().Set("X-Query-Time", fmt.Sprintf("%dms", duration.Milliseconds()))

	if err != nil {
		http.Error(w, "db query error", http.StatusInternalServerError)
		log.Println("query error:", err)
		return
	}
	defer rows.Close()

	var movies []Movie
	for rows.Next() {
		var m Movie
		if err := rows.Scan(&m.ID, &m.Title, &m.Year, &m.ActorCount); err != nil {
			http.Error(w, "scan error", http.StatusInternalServerError)
			log.Println("scan error:", err)
			return
		}
		movies = append(movies, m)
	}
	if err := rows.Err(); err != nil {
		http.Error(w, "rows error", http.StatusInternalServerError)
		log.Println("rows error:", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(movies); err != nil {
		log.Println("encode error:", err)
	}
}
