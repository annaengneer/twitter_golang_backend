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

type MessageGroupInput struct {
	Name      string `json:"name"`
	MemberIDs []int  `json:"member_ids"`
}

type MessageInput struct {
	Body string `json:"body"`
}
