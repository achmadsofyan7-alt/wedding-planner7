package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
)

// NullStr scans a nullable SQL text/date value into a string, converting NULL to "".
type NullStr string

func (n *NullStr) Scan(value interface{}) error {
	var ns sql.NullString
	if err := ns.Scan(value); err != nil {
		return err
	}
	*n = NullStr(ns.String)
	return nil
}

// NullInt64 scans a nullable SQL integer value into int64, converting NULL to 0.
type NullInt64 int64

func (n *NullInt64) Scan(value interface{}) error {
	var ni sql.NullInt64
	if err := ni.Scan(value); err != nil {
		return err
	}
	*n = NullInt64(ni.Int64)
	return nil
}

// NullFloat64 scans a nullable SQL numeric value into float64, converting NULL to 0.
type NullFloat64 float64

func (n *NullFloat64) Scan(value interface{}) error {
	var nf sql.NullFloat64
	if err := nf.Scan(value); err != nil {
		return err
	}
	*n = NullFloat64(nf.Float64)
	return nil
}

// SendJSON writes JSON response with appropriate headers
func SendJSON(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(statusCode)
	_ = json.NewEncoder(w).Encode(data)
}

// ParseJSON parses JSON body regardless of Content-Type (supports application/json & text/plain)
func ParseJSON(r *http.Request, v interface{}) error {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return fmt.Errorf("failed to read body: %w", err)
	}
	defer r.Body.Close()

	if len(strings.TrimSpace(string(body))) == 0 {
		return nil
	}

	return json.Unmarshal(body, v)
}

// ParseInt64 parses any value (string, float64, json.Number, int) to int64
func ParseInt64(val interface{}) int64 {
	if val == nil {
		return 0
	}
	switch v := val.(type) {
	case int64:
		return v
	case int:
		return int64(v)
	case float64:
		return int64(v)
	case string:
		v = strings.TrimSpace(v)
		if n, err := strconv.ParseInt(v, 10, 64); err == nil {
			return n
		}
	case json.Number:
		if n, err := v.Int64(); err == nil {
			return n
		}
	}
	return 0
}

// ParseFloat64 parses any value to float64
func ParseFloat64(val interface{}) float64 {
	if val == nil {
		return 0
	}
	switch v := val.(type) {
	case float64:
		return v
	case int64:
		return float64(v)
	case int:
		return float64(v)
	case string:
		v = strings.TrimSpace(v)
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			return f
		}
	case json.Number:
		if f, err := v.Float64(); err == nil {
			return f
		}
	}
	return 0
}
