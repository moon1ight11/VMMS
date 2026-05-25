package model

// модель пользователя для графкул
type User struct {
	ID        string `json:"id"`
	Email     string `json:"email"`
	Name      string `json:"name"`
	CreatedAt string `json:"createdAt"`
}

// модель авто для графкул
type Car struct {
	ID                   string `json:"id"`
	UserId               string `json:"user_id"`
	Brand                string `json:"brand"`
	Model                string `json:"model"`
	Year                 int    `json:"year"`
	Mileage              int    `json:"mileage"`
	LastOilChangeMileage int    `json:"lastOilChangeMileage"`
}

// модель для ответа при аутентификации
type AuthPayload struct {
	Token string `json:"token"`
	User  *User  `json:"user"`
}
