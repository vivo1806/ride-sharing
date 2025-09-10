package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"ride-sharing/services/api-gateway/grpc_clients"
	"ride-sharing/shared/contracts"
	"time"
)

func handleTripPreview(w http.ResponseWriter, r *http.Request) {
	var reqBody previewTripRequest
	time.Sleep(time.Second * 9)
	if err := json.NewDecoder(r.Body).Decode(&reqBody); err != nil { //:NOTE:decoding the json
		http.Error(w, "failed to parse json data", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()
	//TODO validating the data
	if reqBody.UserID == "" {
		http.Error(w, "user ID is required", http.StatusBadRequest)
		return
	}

	tripService, err := grpc_clients.NewTripServiceClient()
	if err != nil {
		log.Fatal(err)
	}
	defer tripService.Close()
	tripPreview, err := tripService.Client.PreviewTrip(r.Context(), reqBody.ToProto())
	if err != nil {
		log.Printf("failed to preview a trip:%v", err)
		http.Error(w, "failed to preview trip", http.StatusInternalServerError)
		return
	}

	response := contracts.APIResponse{Data: tripPreview}

	writeJSON(w, http.StatusCreated, response)

}

func handleTripStart(w http.ResponseWriter, r *http.Request) {
	var reqBody startTripRequest

	// Decode request body first
	if err := json.NewDecoder(r.Body).Decode(&reqBody); err != nil {
		http.Error(w, "failed to parse json data", http.StatusBadRequest)
		return
	}

	// Optional: simulate delay
	time.Sleep(9 * time.Second)

	tripService, err := grpc_clients.NewTripServiceClient()
	if err != nil {
		log.Printf("failed to connect trip service: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	defer tripService.Close()

	// Context with timeout for gRPC call
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	trip, err := tripService.Client.CreateTrip(ctx, reqBody.toProto())
	if err != nil {
		log.Printf("failed to create trip: %v", err)
		http.Error(w, "failed to create trip", http.StatusBadRequest)
		return
	}

	response := contracts.APIResponse{Data: trip}
	writeJSON(w, http.StatusCreated, response)
}
