//go:build !darwin

package kit

func systemBorders(changed func(bool)) (bool, func()) { return false, nil }
