package main

import (
	"fmt"
	os "os"
	"os/exec"
	"path/filepath"
	"time"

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
	global_anchor ANCHOR

	local_anchors []ANCHOR
	anchors_updates bool 

	tabs []TAB
	num_tabs int
	sel_tab int

	icons ICONS
	
	pwd string

}

type TAB struct {

	entries []string
	num_entries int
	maxlen int

	pwd string
	selection_index int
	gui GUI
	last_time time.Time
}

func new_tab(anchor ANCHOR , path string , anchors_updates * bool) TAB {

	var t TAB 
	t.gui.init()
        t.directory_open(path , anchors_updates)
	t.gui.anchor.init_or_update(anchor.X , anchor.Y)
	t.last_time = time.Now()
        t.pwd = path

	return t
}

func (r * SFM) init() {

	r.state = STATE_FILE_BROWSER
	r.global_anchor.init_or_update(10 , 10)

	r.local_anchors = append(r.local_anchors, r.global_anchor)
	r.anchors_updates = false

	// raylib initialization stuff
        // rl.SetConfigFlags(rl.FlagMsaa4xHint | rl.FlagWindowResizable)
	rl.InitWindow(800 , 450 , "sfm" )
	rl.SetExitKey(rl.KeyCapsLock)
	rl.SetTargetFPS(60)

	// user structs initialization
        r.icons.load_icons()

	pwd , err := os.Getwd()
	if err != nil {
		panic("Could not get the present working directory , WTF are you doing")
	}
	r.pwd = pwd

	// making and baking tabs , fuck yeah 
	r.tabs = append(r.tabs, new_tab(r.global_anchor , pwd , &r.anchors_updates))
	r.sel_tab = 0
        r.num_tabs = len(r.tabs)


}

func (s * SFM)scroll_when_tab_not_visible(){

	width := rl.GetScreenWidth()

	if s.tabs[s.sel_tab].gui.anchor.intx() > (int32(width) - int32(s.tabs[s.sel_tab].gui.width_export)) {
		if s.tabs[s.sel_tab].gui.width_export * 2 < width {
			s.global_anchor.X -= int32(s.tabs[s.sel_tab].gui.width_export)
			s.anchors_updates = true
		}
	}

	if s.tabs[s.sel_tab].gui.anchor.intx() < 0 {
		s.global_anchor.X += int32(s.tabs[s.sel_tab].gui.width_export)
		s.anchors_updates = true
	}

}

func (r * SFM ) draw_tabs() {
	for _ , entries := range r.tabs {
		entries.draw(&r.state , &r.icons)
	}
}

func (r * SFM) run() {
	for !rl.WindowShouldClose(){
		r.update()
		
		rl.BeginDrawing()
		rl.ClearBackground(rl.RayWhite)
                //r.tabs[r.sel_tab].draw(&r.state , &r.icons)
		r.draw_tabs()
		rl.EndDrawing()
	}

}

func (s * SFM)update_anchors(){

	var width int32 = s.global_anchor.X

	for i := 0 ; i < len(s.tabs) ; i++{

		s.local_anchors[i] = ANCHOR{X : width , Y : s.global_anchor.Y}
		width = width + int32(s.tabs[i].gui.width_export) + 10
	}
}

func (t * TAB ) directory_open(path string , anchors_update * bool) {
	
	t.entries = t.entries[:0]

	d_handle , err := os.Open(path)
	if err != nil {
		fmt.Println("Directory : " , path )
		panic("Failed to open directory")
	}
	defer d_handle.Close()

	d_infos , err := d_handle.ReadDir(-1)
	if err != nil {
		panic("Failed to read entries in directory")
	}

	for _ , entry := range d_infos {
		t.entries = append(t.entries, entry.Name())
	}

	var maxlen int = 1

	for _ , entry := range t.entries {
		if len(entry) > maxlen {
			maxlen = len(entry)
		}
	} 
 
        t.maxlen = maxlen
	t.num_entries = len(t.entries)
	t.selection_index = 0

	t.gui.init_rectangle(int32(t.maxlen))
	*anchors_update = true
}


func (r * SFM) update(){

	if rl.IsWindowResized() && r.state == STATE_FILE_BROWSER{
		r.tabs[r.sel_tab].gui.init()
	}
	
	if r.state == STATE_FILE_BROWSER {
		r.tabs[r.sel_tab].gui.scroll_when_not_visible(int32(r.tabs[r.sel_tab].selection_index))
	}

	r.scroll_when_tab_not_visible()

	func () {
		for i := 0 ; i < len(r.tabs) ; i++ {
			if i == r.sel_tab {
				r.tabs[i].gui.am_i_selected = true
			}else{
				r.tabs[i].gui.am_i_selected = false
			}
		}
	}()

	if rl.IsKeyDown(rl.KeyLeftControl) {
		if rl.IsKeyPressed(rl.KeyL){
			if r.tabs[r.sel_tab].selection_index > 0 {
				tmpwd := r.tabs[r.sel_tab].pwd + 
				"/" +
				r.tabs[r.sel_tab].entries[r.tabs[r.sel_tab].selection_index - 1]

				r.handle_new_tab_creation(tmpwd , &r.anchors_updates)

			}else {
				tmpwd := filepath.Dir(r.tabs[r.sel_tab].pwd )
				r.handle_new_tab_creation(tmpwd , &r.anchors_updates)
			}

			
		}
	}

	if r.anchors_updates {

		r.update_anchors()
		
		for i := 0 ; i < len(r.tabs) ; i++{
			r.tabs[i].gui.update_anchor(r.local_anchors[i], int32(r.tabs[i].maxlen))
		}

		r.anchors_updates = false
	}

	if rl.IsKeyPressed(rl.KeyI){
		if r.sel_tab > 0 {
			r.sel_tab -= 1
		}
	}

	if rl.IsKeyPressed(rl.KeyO){
		if r.sel_tab < r.num_tabs - 1 {
			r.sel_tab += 1
		}
	}


	r.tabs[r.sel_tab].input(&r.state , &r.anchors_updates)

	if r.state == STATE_IMAGE_PREVIEW {
		r.tabs[r.sel_tab].gui.update_preview_box()
	}
}

func (r * TAB )  draw(state * int , icons * ICONS){

	switch *state {
		case STATE_FILE_BROWSER : {
			r.gui.draw_items(r.pwd , r.entries ,r.num_entries , *icons )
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
			r.gui.draw_items(r.pwd , r.entries ,r.num_entries , *icons )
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


func (t * TAB) has_hundred_miliseconds_passed() bool {
	elapsed := time.Since(t.last_time)
	duration := 100 * time.Millisecond

	if elapsed > duration {
           return true
	}
	return false
}

func (r * TAB) gamepad_input(state * int , anchors_updates * bool){


	// downwards movement
	if rl.IsGamepadButtonDown( 0 , rl.GamepadButtonLeftFaceDown) ||
	rl.GetGamepadAxisMovement(0 , rl.GamepadAxisLeftY) > 0.5 {
		if r.selection_index < int(r.num_entries) {
			if r.has_hundred_miliseconds_passed(){
				r.selection_index += 1
				r.last_time = time.Now()
			}
		}

	}

	// upwards movement
	if rl.IsGamepadButtonDown( 0 , rl.GamepadButtonLeftFaceUp) || 
	rl.GetGamepadAxisMovement(0 , rl.GamepadAxisLeftY) < -0.5 {
		if r.selection_index > 0 {
			if r.has_hundred_miliseconds_passed(){
				r.selection_index -= 1
				r.last_time = time.Now()
			}
		}
	}

	// rightwards movement
	if rl.IsGamepadButtonPressed(0 , rl.GamepadButtonLeftFaceRight) ||
	rl.IsGamepadButtonPressed(0 , rl.GamepadButtonRightFaceDown) {
		r.handle_file_and_folder_open(state , anchors_updates)
	}

	// leftwards movement
        if rl.IsGamepadButtonPressed(0 , rl.GamepadButtonLeftFaceLeft) ||
	rl.IsGamepadButtonPressed(0 , rl.GamepadButtonRightFaceRight) {
		if *state != STATE_FILE_BROWSER  && *state != STATE_FILE_SEARCH {

			if *state == STATE_IMAGE_PREVIEW  && r.gui.preview_image_loaded{
				rl.UnloadTexture(r.gui.preview_image)
				r.gui.preview_image_loaded = false
			}
			*state = STATE_FILE_BROWSER   
		}else{
			selected_item := filepath.Dir(r.pwd)

			if is_dir(selected_item){
				r.directory_open(selected_item , anchors_updates)
				r.pwd = selected_item
			}else{
				fmt.Println("at the root")
			}

		}
	}
 


}

func (r * TAB) input(state * int , anchors_updates * bool){

	if rl.IsGamepadAvailable(0){
		r.gamepad_input(state , anchors_updates)
	}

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
		r.handle_file_and_folder_open(state , anchors_updates)
	}

	if rl.IsKeyPressed(rl.KeyRight){
		r.handle_file_and_folder_open(state , anchors_updates)
	}

	       
	if rl.IsKeyPressed(rl.KeyLeft) {
		if *state != STATE_FILE_BROWSER  && *state != STATE_FILE_SEARCH {

			if *state == STATE_IMAGE_PREVIEW  && r.gui.preview_image_loaded{
				rl.UnloadTexture(r.gui.preview_image)
				r.gui.preview_image_loaded = false
			}
			*state = STATE_FILE_BROWSER   
		}else{
			selected_item := filepath.Dir(r.pwd)

			if is_dir(selected_item){
				r.directory_open(selected_item, anchors_updates)
				r.pwd = selected_item
			}else{
				fmt.Println("at the root")
			}

		}
	}

	if rl.IsKeyPressed(rl.KeyH) {

		if *state != STATE_FILE_BROWSER && *state != STATE_FILE_SEARCH {

			if *state == STATE_IMAGE_PREVIEW  && r.gui.preview_image_loaded{
				rl.UnloadTexture(r.gui.preview_image)
				r.gui.preview_image_loaded = false
			}
			*state = STATE_FILE_BROWSER   
		}else{
			selected_item := filepath.Dir(r.pwd)

			if is_dir(selected_item){
				r.directory_open(selected_item , anchors_updates)
				r.pwd = selected_item
			}else{
				fmt.Println("at the root")
			}

		}
	}
 
	if rl.IsKeyDown(rl.KeyLeftControl){
		
		if rl.IsKeyPressed(rl.KeyS) {
			// lets toggle the search state with same key 
			// who even gives a fuck anyway

			if *state == STATE_FILE_BROWSER {
				*state = STATE_FILE_SEARCH
			}else if *state == STATE_FILE_SEARCH {
				*state = STATE_FILE_BROWSER
			}

		}

	}

}

func (r * TAB) handle_file_and_folder_open(state * int , anchors_updates * bool) {
        
	var selected_item string 
	
	if r.selection_index == 0 {
		selected_item = filepath.Dir(r.pwd)
	}else {
		selected_item = r.pwd + "/" + r.entries[r.selection_index - 1]  
	}
	
	if is_image_file_by_extension(selected_item){

		*state = STATE_IMAGE_PREVIEW
              	r.gui.preview_image = rl.LoadTexture(selected_item) 
		r.gui.preview_image_loaded = true
		r.gui.preview_image_scale = 1
		return
	}
	

	if is_dir(selected_item){
		r.directory_open(selected_item , anchors_updates)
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


func (r * SFM) handle_new_tab_creation(path string , anchors_updates * bool){

	// basically checking if the tab is last tab or not 
	if r.sel_tab == (r.num_tabs - 1){
		
		new_anchor_x := func () int32{
			var retval int32 = r.global_anchor.X
			for _ , entries := range r.tabs {
				retval = retval + int32(entries.gui.width_export) + int32(entries.gui.gap) 
			}
			fmt.Println("new width found was " , retval)
                        return retval
		}()

		var new_anchor ANCHOR = ANCHOR{
			X : new_anchor_x,
			Y : r.global_anchor.Y,
		}

		r.tabs = append(r.tabs, new_tab(new_anchor , path , anchors_updates ))
		r.local_anchors = append(r.local_anchors, new_anchor)
		r.sel_tab += 1
		r.num_tabs += 1
	}else{
		var new_tabs []TAB = r.tabs[:r.sel_tab]
		new_tabs = append(new_tabs, new_tab(r.global_anchor , path , anchors_updates))
		new_tabs = append(new_tabs, r.tabs[r.sel_tab:]...)
		r.tabs = r.tabs[:0]
		r.tabs = append(r.tabs, new_tabs...)
		r.local_anchors = append(r.local_anchors, r.global_anchor)
		r.sel_tab += 1
		r.num_tabs += 1

		fmt.Println("len = ", len(new_tabs) , "tabs len = " , len(r.tabs) )

	}
}


