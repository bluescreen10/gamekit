package component

// platform is the native layer of the backend that the program uses.
var platform Platform

// SetPlatform makes p the native layer of the components. A backend calls it
// one time, before it creates the first window.
func SetPlatform(p Platform) {
	platform = p
}
