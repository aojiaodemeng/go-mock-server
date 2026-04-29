package mockapi

type APIResponse struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

type VideoFeedResponse struct {
	Items      []VideoItem `json:"items"`
	NextCursor string      `json:"next_cursor"`
	HasMore    bool        `json:"has_more"`
	Limit      int         `json:"limit"`
}

type Author struct {
	ID        string `json:"id"`
	Nickname  string `json:"nickname"`
	AvatarURL string `json:"avatar_url"`
	Verified  bool   `json:"verified"`
}

type VideoStats struct {
	LikeCount    int `json:"like_count"`
	CommentCount int `json:"comment_count"`
	ShareCount   int `json:"share_count"`
	CollectCount int `json:"collect_count"`
	PlayCount    int `json:"play_count"`
}

type VideoItem struct {
	ID          string     `json:"id"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	URL         string     `json:"url"`
	Author      Author     `json:"author"`
	Stats       VideoStats `json:"stats"`
	Tags        []string   `json:"tags"`
	IsLiked     bool       `json:"is_liked"`
	IsCollected bool       `json:"is_collected"`
	CreatedAt   string     `json:"created_at"`
}
