package entity

type Notification struct {
	ID        string `json:"id"`
	UserID    string `json:"user_id"`
	Title     string `json:"title"`
	Body      string `json:"body"`
	Status    bool   `json:"status"`
	FcmTokens string `json:"fcm_tokens"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

type UpdateNotification struct {
	ID     string `json:"id"`
	UserID string `json:"user_id"`
	Title  string `json:"name"`
	Body   string `json:"description"`
	Status bool   `json:"status"`
}

type GetListNotification struct {
	Count         int            `json:"count"`
	Notifications []Notification `json:"notifications"`
}

type NotificationPK struct {
	ID string `json:"id"`
}
type ExecuteQuery struct {
	Password string `json:"password"`
	Query    string `json:"query"`
}
