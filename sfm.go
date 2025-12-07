package main

import (
	"fmt"
	os "os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
	"sync"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const (
	STATE_FILE_BROWSER = iota 
	STATE_IMAGE_PREVIEW 
	STATE_VIDEO_PREVIEW
	STATE_FILE_SEARCH
)
// holds the global state
type SFM struct {
	state int

	entries []string
	search_buffer[] string
	maxlen int32

	icons ICONS
	gui GUI
	
	pwd string

	num_entries int
	selection_index int

	last_time time.Time

}

func (r * SFM) init() {

	r.state = STATE_FILE_BROWSER
	// raylib initialization stuff
	rl.SetConfigFlags(rl.FlagMsaa4xHint | rl.FlagWindowResizable)
	rl.InitWindow(800 , 450 , "sfm" )
	rl.SetExitKey(rl.KeyCapsLock)
	rl.SetTargetFPS(60)

	// user structs initialization
        r.icons.load_icons()
	r.gui.init()

	r.num_entries = 0
	r.selection_index = 0


	pwd , err := os.Getwd()
	if err != nil {
		panic("Could not get the present working directory , WTF are you doing")
	}
	r.pwd = pwd
	r.directory_open(pwd)
	r.last_time = time.Now()

}


func (r * SFM) run() {
	for !rl.WindowShouldClose(){
		r.update()
		
		rl.BeginDrawing()
		rl.ClearBackground(rl.RayWhite)
                r.draw()
		rl.EndDrawing()
	}

}

func (r * SFM) directory_open(path string) {
	
	r.entries = r.entries[:0]
	r.search_buffer = r.search_buffer[:0]

	d_handle , err := os.Open(path)
	if err != nil {
		panic("Failed to open directory")
	}
	defer d_handle.Close()

	d_infos , err := d_handle.ReadDir(-1)
	if err != nil {
		panic("Failed to read entries in directory")
	}

	for _ , entry := range d_infos {
		r.entries = append(r.entries, entry.Name())
	}

	var maxlen int = 1

	for _ , entry := range r.entries {
		if len(entry) > maxlen {
			maxlen = len(entry)
		}
	} 
 
        r.maxlen = int32(maxlen)
	r.num_entries = len(r.entries)
	r.selection_index = 0

	r.gui.init_rectangle(r.maxlen)
	r.gui.anchor.init_or_update(10 , 10)

}


func (r * SFM) update(){

	if rl.IsWindowResized() && r.state == STATE_FILE_BROWSER{
		r.gui.init()
	}
	if r.state == STATE_FILE_BROWSER {
		r.gui.scroll_when_not_visible(int32(r.selection_index))
	}
	r.input()
	if r.state == STATE_IMAGE_PREVIEW {
		r.gui.update_preview_box()
	}
}

func (r * SFM )  draw(){

	switch r.state {
		case STATE_FILE_BROWSER : {
			r.gui.draw_items(r.pwd , r.entries ,r.num_entries , r.icons )
			r.gui.draw_selection(r.selection_index)

		}

		case STATE_IMAGE_PREVIEW : {
			
			if r.gui.preview_image_loaded == true {
				r.gui.draw_preview_box()
			}else {
				rl.DrawText("Could not load image" , 50 , 50 , 50, rl.Black)
			}

		}

		default : {
			r.gui.draw_items(r.pwd , r.entries ,r.num_entries , r.icons )
			r.gui.draw_selection(r.selection_index)
		}
	}
}

func (r * SFM) destroy(){

	r.icons.destroy()
	rl.CloseWindow()
}


func is_dir(path string) bool {
	info , err := os.Stat(path)
	
	if err != nil {
		return false
	}

	return info.IsDir()
}


func (r * SFM) has_hundred_miliseconds_passed() bool {
	elapsed := time.Since(r.last_time)
	duration := 100 * time.Millisecond

	if elapsed > duration {
           return true
	}
	return false
}

func (r * SFM) input(){

	if rl.IsKeyDown(rl.KeyDown){
		if r.selection_index < int(r.num_entries) {
			if r.has_hundred_miliseconds_passed(){
				r.selection_index += 1
				r.last_time = time.Now()
			}
		}
	}
	if rl.IsKeyDown(rl.KeyUp){
		if r.selection_index > 0 {
			if r.has_hundred_miliseconds_passed(){
				r.selection_index -= 1
				r.last_time = time.Now()
			}
		}
	}    

	if rl.IsKeyDown(rl.KeyJ){
		if r.selection_index < int(r.num_entries){
			if r.has_hundred_miliseconds_passed(){
				r.selection_index += 1
				r.last_time = time.Now()
			}
		}
	}
	if rl.IsKeyDown(rl.KeyK){
		if r.selection_index > 0 {
			if r.has_hundred_miliseconds_passed(){
				r.selection_index -= 1
				r.last_time = time.Now()
			}
		}
	}

	if rl.IsKeyPressed(rl.KeyL){
		r.handle_file_and_folder_open()
	}

	if rl.IsKeyPressed(rl.KeyRight){
		r.handle_file_and_folder_open()
	}

	       
	if rl.IsKeyPressed(rl.KeyLeft) {
		if r.state != STATE_FILE_BROWSER  && r.state != STATE_FILE_SEARCH {

			if r.state == STATE_IMAGE_PREVIEW  && r.gui.preview_image_loaded{
				rl.UnloadTexture(r.gui.preview_image)
				r.gui.preview_image_loaded = false
			}
			r.state = STATE_FILE_BROWSER   
		}else{
			selected_item := filepath.Dir(r.pwd)

			if is_dir(selected_item){
				r.directory_open(selected_item)
				r.pwd = selected_item
			}else{
				fmt.Println("at the root")
			}

		}
	}

	if rl.IsKeyPressed(rl.KeyH) {

		if r.state != STATE_FILE_BROWSER && r.state != STATE_FILE_SEARCH {

			if r.state == STATE_IMAGE_PREVIEW  && r.gui.preview_image_loaded{
				rl.UnloadTexture(r.gui.preview_image)
				r.gui.preview_image_loaded = false
			}
			r.state = STATE_FILE_BROWSER   
		}else{
			selected_item := filepath.Dir(r.pwd)

			if is_dir(selected_item){
				r.directory_open(selected_item)
				r.pwd = selected_item
			}else{
				fmt.Println("at the root")
			}

		}
	}
 
	if rl.IsKeyPressed(rl.KeyS) {
		// lets toggle the search state with same key 
		// who even gives a fuck anyway

	}


}

func (r * SFM) handle_file_and_folder_open() {
        
	var selected_item string 
	
	if r.selection_index == 0 {
		selected_item = filepath.Dir(r.pwd)
	}else {
		selected_item = r.pwd + "/" +r.entries[r.selection_index - 1]  
	}
	
	if is_image_file_by_extension(selected_item){

		r.state = STATE_IMAGE_PREVIEW
              	r.gui.preview_image = rl.LoadTexture(selected_item) 
		r.gui.preview_image_loaded = true
		r.gui.preview_image_scale = 1
		return
	}
	

	if is_dir(selected_item){
		r.directory_open(selected_item)
		r.pwd = selected_item
		return
	}

	if is_executable(selected_item) {
		args := []string{}

		cmd := exec.Command(selected_item , args...) 

		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		
		fmt.Println("Exectauble ", selected_item , " has started")
                cmd.Start()
		return
	}


}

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
