package notifications

import "time"

type GetNotifications struct {
	Id int 					`json:"id"`
	Description string 		`json:"description"`
	User_id 	string 		`json:"user_id"`
	Status		bool		`json:"status"`
	Created_at 	time.Time 	`json:"created_at"`
}

type PostNotifications struct {
	Description string  `json:"description"`
	User_id string		`json:"user_id"`
}

type NotifacationIdentity struct {
	Admin_id string	
	
}