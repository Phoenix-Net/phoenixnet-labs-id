package model

// ClientCategory is a folder that groups clients in the app list of the users
// It only changes how the apps are shown and never who can sign in to them
type ClientCategory struct {
	Base

	Name string
	// Icon is the name of a Solar icon
	Icon string
	// Position orders the categories, starting with the lowest
	Position int

	Clients []Client `gorm:"foreignKey:CategoryId;references:ID"`
}
