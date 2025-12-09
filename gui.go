package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

type ICONS struct {
	image rl.Texture2D
	video rl.Texture2D
	folder rl.Texture2D
	code rl.Texture2D
	file rl.Texture2D
	execu rl.Texture2D
}

// impl of ICON @START@
func (i * ICONS) load_icons(){
	i.image = rl.LoadTexture ("./icons/image_icon.png")
	i.video = rl.LoadTexture ("./icons/video_icon.png")
	i.folder = rl.LoadTexture("./icons/folder_icon.png")
	i.code = rl.LoadTexture  ("./icons/code_icon.png")
	i.file = rl.LoadTexture  ("./icons/file_icon.png")
	i.execu = rl.LoadTexture("./icons/exe_icon.png")
}

func (i * ICONS) destroy(){
	rl.UnloadTexture(i.file)
	rl.UnloadTexture(i.code)
	rl.UnloadTexture(i.video)
	rl.UnloadTexture(i.folder)
	rl.UnloadTexture(i.image)
	rl.UnloadTexture(i.execu)
}

// impl of ICON @END@

// anchor : this is the the structure to which 
//          every single ui item is relative to 

type ANCHOR struct {
	X int32 
	Y int32 
}

// impl of ANCHOR @START@
func (a * ANCHOR) init_or_update(x int32 , y int32){
      a.X = x 
      a.Y = y
}

func (a * ANCHOR) intx() int32 {
	return a.X
}

func (a * ANCHOR) inty() int32 {
	return a.Y
}

func (a * ANCHOR) floatx() float32 {
	return float32(a.X)
}

func (a * ANCHOR) floaty() float32 {
	return float32(a.Y)
}

// impl of ANCHOR @END@

type GUI struct {
	anchor ANCHOR
	scale float32

	font rl.Font
	font_size float32
	
	item_rec rl.Rectangle
	gap float32
	offset float32

	iconsize float32 

	preview_image rl.Texture2D
	preview_image_loaded bool
	preview_image_scale float32
	
	width_export int
	am_i_selected bool
}

// impl of GUI @START@

func (g * GUI ) init() {
	g.anchor.init_or_update(10 , 10 )
	g.scale = 1 // default : @TODO@ make an option to change later 
	g.font_size = 16 * g.scale // default : @TODO@ make an option to change later
	g.gap = 10
	
	g.iconsize = g.font_size * 3

	g.font = rl.LoadFontEx(
		// lets just say this the the default for now
		// @TODO@ make an option to change it later
		// maybe .config directory or something
		"/usr/share/fonts/TTF/FiraSans-Bold.ttf",
		int32(g.font_size * g.scale) ,
		nil , 
		250,
	)

	g.preview_image_scale = 1
	g.preview_image_loaded = false

}

func (g * GUI) init_rectangle( max_len int32 ) {

	if max_len == 0 {
		max_len = 5
	}
	width := (float32(max_len) * g.font_size )+ g.iconsize + g.gap
	g.item_rec = rl.NewRectangle(0 , 0 , width * g.scale , g.iconsize )
	g.offset = g.iconsize + g.gap

	g.width_export = int(width)

}

func (g * GUI ) update_anchor(anchor ANCHOR , max_len int32) {
     g.anchor = anchor
     g.init_rectangle(max_len)
}

func (g * GUI) scroll_when_not_visible(selection_index int32 ) {

	if g.offset *  float32(selection_index) + g.anchor.floaty() >  float32(rl.GetScreenHeight())/4 * 3 {
		g.anchor.Y -= int32(g.offset)
	}else if g.offset * float32(selection_index) + g.anchor.floaty() < 0 {
		g.anchor.Y += int32(g.offset)
	} 
}

func (g * GUI )  draw_selection(selection_index int) {

	tmprec := g.item_rec
	tmprec.X = g.anchor.floatx()
	tmprec.Y = g.anchor.floaty() + float32(selection_index) * g.offset

	if g.am_i_selected == false{
		rl.DrawRectangleLinesEx(tmprec , 5 , rl.Gray)

	}else{
		rl.DrawRectangleLinesEx(tmprec , 5 , rl.Green)

	}

}

func (g * GUI ) draw_items(pwd string , entries []string , num_entries int , icon ICONS) {

	g.draw_rectangle_with_text_and_icon(g.anchor.intx() , g.anchor.inty() , g.item_rec , " .. " , icon.folder)


	for i := 1 ; i < int(num_entries + 1) ; i++ {

		todraw := func() rl.Texture2D {
			current_file := entries[i - 1]
			if is_dir(pwd + "/" + current_file){
				return icon.folder
			}else if is_code_file_by_extension(current_file){
                                return icon.code
			}else if is_image_file_by_extension(current_file){
				return icon.image
			}else if is_video_file_by_extension(current_file){
				return icon.video
			}else if is_executable(pwd + "/" + current_file){
				return icon.execu
			}else {
				return icon.file
			}
		}()

        	g.draw_rectangle_with_text_and_icon(
			g.anchor.intx(),
			g.anchor.inty() + (int32(g.offset) * int32(i)),
			g.item_rec,
                        entries[i - 1],
			todraw,
		)       
	}
}


func (g * GUI) draw_rectangle_with_text_and_icon(x int32 , y int32 , rec rl.Rectangle , text string , icon rl.Texture2D) {
	
	tmprec := g.item_rec
	tmprec.X = float32(x) 
	tmprec.Y = float32(y)

	rl.DrawRectangleRec(tmprec, rl.Orange)
	g.draw_icon(float32(x) , float32(y) , icon)
	rl.DrawTextEx(
		g.font , 
		text , 
		rl.Vector2{
			X : float32(x) + g.iconsize + g.gap , 
			Y : float32(y) + g.font_size,
		} , 
		g.font_size , 
		5 ,
		rl.Black,
	)
	
}

func (g * GUI) draw_icon(x float32 , y float32 , icon rl.Texture2D){
	srcrec :=  rl.NewRectangle(0 , 0 , float32(icon.Width) , float32(icon.Height))
	dstrec :=  rl.NewRectangle(x , y , g.iconsize , g.iconsize)

	rl.DrawTexturePro(icon , srcrec , dstrec , rl.Vector2{X : 0 , Y : 0} , 0 , rl.White)
}


func (g * GUI) draw_preview_box() {

	srcrec := rl.NewRectangle(0,0,float32(g.preview_image.Height) , float32(g.preview_image.Width))
	dstrec := rl.NewRectangle(
		0,0,
		float32(g.preview_image.Width) * g.preview_image_scale ,
		float32(g.preview_image.Height) * g.preview_image_scale ,
	)

	rl.DrawTexturePro(g.preview_image , srcrec , dstrec , rl.Vector2{X : 0 , Y : 0} , 0 , rl.White)

}

func (g * GUI ) update_preview_box(){
        if rl.GetMouseWheelMove() > 0 {
		if g.scale < 5.0 {
			g.preview_image_scale += 0.1
		}
	}
        
	if rl.GetMouseWheelMove() < 0 {
		if g.scale > 0.2 {
			g.preview_image_scale -= 0.1
		}
	}

}


func (g * GUI ) draw_search_box(term string , max_len int32 ){



}

// impl of GUI @END@

// some helpers @start@


// some helpers @end@
