package authhttp

import (
	"io"
	"log"
	"mime"
	"net/http"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	"github.com/mintthiha/party-games/server/internal/protocol"
)

// maxBodyBytes is far more than any form here needs.
const maxBodyBytes = 8 << 10

// unmarshalOpts matches the WebSocket side: an older server tolerates fields a
// newer client adds.
var unmarshalOpts = protojson.UnmarshalOptions{DiscardUnknown: true}

// readJSON parses the request body into msg. If it cannot, it writes the error
// response itself and returns false, and the caller should just return.
func readJSON(w http.ResponseWriter, r *http.Request, msg proto.Message) bool {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		writeError(w, http.StatusUnsupportedMediaType, "bad_request")
		return false
	}
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	if err != nil {
		writeError(w, http.StatusBadRequest, "bad_request")
		return false
	}
	if err := unmarshalOpts.Unmarshal(data, msg); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request")
		return false
	}
	return true
}

// writeJSON sends msg as the response body.
func writeJSON(w http.ResponseWriter, status int, msg proto.Message) {
	data, err := protojson.Marshal(msg)
	if err != nil {
		// We built a bad message: a bug on our side, not the client's.
		log.Printf("auth: marshal response: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store") // replies are about one person
	w.WriteHeader(status)
	// Safe to ignore: a failed write means the browser has gone.
	_, _ = w.Write(data)
}

// writeError sends an ErrorInfo. The code is what the client translates.
func writeError(w http.ResponseWriter, status int, code string) {
	writeJSON(w, status, &protocol.ErrorInfo{Code: code, Message: http.StatusText(status)})
}
