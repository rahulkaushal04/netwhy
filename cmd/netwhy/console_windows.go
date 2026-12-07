package main

import "golang.org/x/sys/windows"

// The ✓ and ✗ marks are UTF-8, which older Windows consoles do not show unless
// told. This fails harmlessly when output is not a console.
func init() { windows.SetConsoleOutputCP(65001) }
