package main 

import (
	"path/filepath"
	"strings"
	"os"
	"sync"
)


var videoExtensions = map[string]bool{
	".mp4":  true,
	".mkv":  true,
	".avi":  true,
	".mov":  true,
	".wmv":  true,
	".flv":  true,
	".webm": true,
}
func is_video_file_by_extension(filename string) bool {
	ext := filepath.Ext(filename)
	ext = strings.ToLower(ext)
	return videoExtensions[ext]
}

var imageExtensions = map[string]bool{
	".jpg":  true,
	".jpeg": true,
	".png":  true,
	".gif":  true,
	".bmp":  true,
	".webp": true,
	".tiff": true,
	".svg":  true,
}
func is_image_file_by_extension(filename string) bool {
	ext := filepath.Ext(filename)
	ext = strings.ToLower(ext)
	return imageExtensions[ext]
}

var codeExtensions = map[string]bool{
	".c":    true,
	".h":    true,
	".cpp":  true,
	".cxx":  true,
	".hpp":  true,
	".d":    true,
	".rs":   true,
	".zig":  true,
	".ha":   true,
	".odin": true,
	".b":    true,
	".hx":   true,
	".bf":   true,
	".jai":  true,
	".nim":  true,
	".asm":  true,
	".s":    true,

	".go":   true,
	".swift":true,
	".java": true,
	".cs":   true,
	".kt":   true,
	".kts":  true,
	".dart": true,
	
	".hs":   true,
	".ml":   true,
	".mli":  true,
	".fs":   true,
	".clj":  true,
	".lisp": true,
	".scm":  true,
	".erl":  true,
	".ex":   true,
	".exs":  true,

	".py":   true,
	".js":   true,
	".ts":   true,
	".jsx":  true,
	".tsx":  true,
	".php":  true,
	".rb":   true,
	".pl":   true,
	".sh":   true,
	".bat":  true,
	".ps1":  true,
	".lua":  true,
	".tcl":  true,
	
	".pas":  true,
	".ada":  true,
	".f":    true,
	".f90":  true,
	".sql":  true,

	".html": true,
	".vue":  true,
	".css":  true,
	".scss": true,
	".json": true,
	".jsonc":true,
	".xml":  true,
	".yaml": true,
	".toml": true,
	".tex":  true,
	".sty":  true,
	".cls":  true,
	".md":   true,
	".txt":  true,
}

func is_code_file_by_extension(filename string) bool {
	ext := filepath.Ext(filename)
	ext = strings.ToLower(ext)
	return codeExtensions[ext]
}

func is_executable(filePath string) bool {
	
	info, err := os.Stat(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			// File doesn't exist, so it's not executable
			return false 
		}
		return false 
	}

	// 2. Check the permission bits
	// The executable bit for the owner is 0100 (or os.ModePerm & 0100)
	// We check if the mode has the executable bit set.
	// Note: On Windows, this will typically return true for any non-directory
	// file, as Windows permissions work differently (any non-directory file
	// can typically be "executed" if it has an associated application).
	// On Unix-like systems, this specifically checks the 'x' permission bit.
	return info.Mode().Perm()&0111 != 0
}


func find_subtring_concurrent(
	entries []string , sub string , 
	result chan []string , done * sync.WaitGroup) {

		defer done.Done()
		var buffer []string
		for _ , entry := range entries {
			if strings.Contains(entry , sub) {
                            buffer = append(buffer , entry)
			}
		}

		result <- buffer
}
