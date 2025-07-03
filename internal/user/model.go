package user

type User struct {
	ID       string `json:"id"`
	Username string `json:"name"`
	Password string `json:"-"`
	Email    string `json:"email"`
}
