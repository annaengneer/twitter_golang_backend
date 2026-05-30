package handlers

type SignupInput struct {
	Email    string
	Password string
}

type LoginInput struct {
	Email    string
	Password string
}

type TweetInput struct {
	Body string `json:"body"`
}
