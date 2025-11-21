package main

import (
	"fmt"
	"image"
	"image/draw"
	"image/jpeg"
	"io/ioutil"
	"os"
	"time"

	"github.com/golang/freetype"
	"github.com/golang/freetype/truetype"
)

const (
	videoWidth  = 1920
	videoHeight = 1080
	fontSize    = 100
	fontFile    = "./Roboto-Regular.ttf"
)

func main() {
	// 出力する映像ファイルを作成
	videoFile, err := os.Create("output.jpg")
	if err != nil {
		fmt.Println("映像ファイルを作成できませんでした:", err)
		return
	}
	defer videoFile.Close()

	// 黒背景の画像を作成
	img := image.NewRGBA(image.Rect(0, 0, videoWidth, videoHeight))
	draw.Draw(img, img.Bounds(), image.Black, image.ZP, draw.Src)

	// フォントを読み込み
	font, err := loadFont(fontFile, fontSize)
	if err != nil {
		fmt.Println("フォントを読み込めませんでした:", err)
		return
	}

	// 時間を表示して画像に描画
	ticker := time.NewTicker(time.Second)
	for range ticker.C {
		now := time.Now().Format("15:04:05")
		drawTime(img, now, font)
		saveFrame(img, videoFile)
		fmt.Println(now) // コンソールに現在の時刻を出力
	}
}

// フォントを読み込む関数
func loadFont(fontFile string, size float64) (*truetype.Font, error) {
	fontData, err := ioutil.ReadFile(fontFile)
	if err != nil {
		return nil, err
	}
	font, err := truetype.Parse(fontData)
	if err != nil {
		return nil, err
	}
	return font, nil
}

// 時間を画像に描画する関数
func drawTime(img draw.Image, text string, font *truetype.Font) {
	c := freetype.NewContext()
	c.SetDPI(72)
	c.SetFont(font)
	c.SetFontSize(fontSize)
	c.SetClip(img.Bounds())
	c.SetDst(img)
	c.SetSrc(image.White)
	pt := freetype.Pt(videoWidth/2, videoHeight/2)
	c.DrawString(text, pt)
}

// 画像をフレームとして保存する関数
func saveFrame(img image.Image, file *os.File) {
	err := jpeg.Encode(file, img, nil)
	if err != nil {
		fmt.Println("フレームを保存できませんでした:", err)
	}
}
