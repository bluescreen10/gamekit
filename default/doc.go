// Package defaultgamekit registers the default backends of all GameKit
// subsystems for the target platform. Import this package for its side effect:
//
//	import _ "github.com/bluescreen10/gamekit/default"
//
// The import has the same effect as the imports of
// [github.com/bluescreen10/gamekit/ui/default],
// [github.com/bluescreen10/gamekit/gpu/default] and
// [github.com/bluescreen10/gamekit/audio/default]. Those packages select the
// backends and document the build requirements of each platform.
//
// A program that uses only one subsystem should import the default package of
// that subsystem. This package links all the backends into the program.
package defaultgamekit
