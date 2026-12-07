package database

import "encoding/json"

func (u User) String() string {
	b, _ := json.MarshalIndent(u, "", "  ")
	return string(b)
}
