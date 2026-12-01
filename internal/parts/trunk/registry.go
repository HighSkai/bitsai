// Package trunk draws the trunk and hands branch sockets and the apex to the branches.
package trunk

import "github.com/HighSkai/bitsai/internal/parts"

var Options = []parts.Option{
	{ID: "informal-upright", Name: "Informal Upright", Colors: []string{"pine bark"}, Generate: informalUpright},
}
