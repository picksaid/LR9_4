package main

import (
	"encoding/json"
	"errors"
	"net/http"
)

// statsHandler обслуживает POST /stats. maxItems защищает от гигантских выборок.
type statsHandler struct {
	maxItems int
}

type sample struct {
	Numbers []float64 `json:"numbers"`
}

type summary struct {
	Count    int     `json:"count"`
	Mean     float64 `json:"mean"`
	Variance float64 `json:"variance"`
}

var errTooMany = errors.New("too many numbers")

func (h statsHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		replyError(w, http.StatusMethodNotAllowed, "use POST")
		return
	}
	var in sample
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&in); err != nil {
		replyError(w, http.StatusBadRequest, "bad json: "+err.Error())
		return
	}
	if len(in.Numbers) > h.maxItems {
		replyError(w, http.StatusRequestEntityTooLarge, errTooMany.Error())
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(calc(in.Numbers))
}

func replyError(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

// calc: двухпроходный расчёт, для HTTP-версии выборки небольшие.
func calc(xs []float64) summary {
	if len(xs) == 0 {
		return summary{}
	}
	n := float64(len(xs))
	var total float64
	for _, x := range xs {
		total += x
	}
	mean := total / n
	var dev float64
	for _, x := range xs {
		dev += (x - mean) * (x - mean)
	}
	return summary{Count: len(xs), Mean: mean, Variance: dev / n}
}
