package mockapi

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
)

func HandleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	writeJSON(w, http.StatusOK, APIResponse{
		Code:    0,
		Message: "ok",
		Data: map[string]string{
			"service": "go-mock-server",
			"time":    time.Now().Format(time.RFC3339),
		},
	})
}

func HandleVideoFeed(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	query := r.URL.Query()
	delayMS := parseInt(query.Get("delay_ms"), 0)
	if delayMS > 0 {
		if delayMS > 3000 {
			delayMS = 3000
		}
		time.Sleep(time.Duration(delayMS) * time.Millisecond)
	}

	if strings.EqualFold(query.Get("error"), "true") {
		writeError(w, http.StatusInternalServerError, "mock video feed error")
		return
	}

	limit := parseInt(query.Get("limit"), 6)
	if limit < 1 {
		limit = 1
	}
	if limit > 20 {
		limit = 20
	}

	cursor := parseInt(query.Get("cursor"), 0)
	if cursor < 0 {
		cursor = 0
	}

	if strings.EqualFold(query.Get("refresh"), "true") {
		cursor = time.Now().Second() % len(mockVideos)
	}

	items := make([]VideoItem, 0, limit)
	for i := 0; i < limit; i++ {
		source := mockVideos[(cursor+i)%len(mockVideos)]
		item := source
		round := (cursor + i) / len(mockVideos)
		if round > 0 {
			item.ID = item.ID + "_r" + strconv.Itoa(round)
		}
		item.Stats = varyStats(item.Stats, cursor+i)
		item.IsLiked = (cursor+i)%5 == 0
		item.IsCollected = (cursor+i)%7 == 0
		items = append(items, item)
	}

	nextCursor := strconv.Itoa(cursor + limit)
	writeJSON(w, http.StatusOK, APIResponse{
		Code:    0,
		Message: "success",
		Data: VideoFeedResponse{
			Items:      items,
			NextCursor: nextCursor,
			HasMore:    true,
			Limit:      limit,
		},
	})
}

func HandleVideoDetail(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	id := strings.TrimPrefix(r.URL.Path, "/api/videos/")
	id = strings.TrimSpace(id)
	if id == "" || id == "feed" {
		writeError(w, http.StatusNotFound, "video not found")
		return
	}

	baseID := strings.Split(id, "_r")[0]
	for _, item := range mockVideos {
		if item.ID == baseID {
			item.ID = id
			writeJSON(w, http.StatusOK, APIResponse{
				Code:    0,
				Message: "success",
				Data:    item,
			})
			return
		}
	}

	writeError(w, http.StatusNotFound, "video not found")
}

func WithCORS(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next(w, r)
	}
}

func varyStats(stats VideoStats, seed int) VideoStats {
	stats.LikeCount += seed * 17
	stats.CommentCount += seed % 53
	stats.ShareCount += seed % 37
	stats.CollectCount += seed % 89
	stats.PlayCount += seed * 211
	return stats
}

func writeJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		log.Printf("write response failed: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, APIResponse{
		Code:    status,
		Message: message,
	})
}

func parseInt(value string, fallback int) int {
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}
