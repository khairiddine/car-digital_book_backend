package models
type Notifications struct {
     Title	   string `bson:"title" json:"title"`
     Body      string `bson:"body" json:"body"`
	Tokens []string `json:"tokens" bson:"tokens"`
  
}