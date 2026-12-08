//go:build !windows

package app

// pickImageFile has no native dialog outside Windows; banners can still be
// copied into data/interface/gx/season by hand.
func pickImageFile(title string) (string, bool) { return "", false }
