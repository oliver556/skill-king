package httpserver

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	appdoctor "github.com/oliver556/skill-king/internal/app/doctor"
)

type DoctorService interface {
	Check(context.Context) appdoctor.Report
	Run(context.Context) appdoctor.Report
}

func registerDoctorRoutes(mux *http.ServeMux, service DoctorService) {
	mux.HandleFunc("GET /api/doctor", getDoctorHandler(service))
	mux.HandleFunc("POST /api/doctor/run", runDoctorHandler(service))
}

func getDoctorHandler(service DoctorService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeAPIError(w, http.StatusServiceUnavailable, "service_unavailable", "doctor service is unavailable", "")
			return
		}
		writeJSON(w, http.StatusOK, service.Check(r.Context()))
	}
}

func runDoctorHandler(service DoctorService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeAPIError(w, http.StatusServiceUnavailable, "service_unavailable", "doctor service is unavailable", "")
			return
		}
		if r.Body != nil {
			var payload struct{}
			decoder := json.NewDecoder(io.LimitReader(r.Body, 1<<16))
			decoder.DisallowUnknownFields()
			if err := decoder.Decode(&payload); err != nil && !errors.Is(err, io.EOF) {
				writeAPIError(w, http.StatusBadRequest, "invalid_request", "invalid doctor run request", err.Error())
				return
			}
		}
		writeJSON(w, http.StatusOK, service.Run(r.Context()))
	}
}
