package main

import (
	"context"
	"log"
	"os"
	"os/signal"

	"github.com/notedit/rtmp"
)

func main() {
	// RTMPサーバーのURLを指定します
	serverURL := "rtmp://example.com/live"

	video := "video.mov"

	// RTMPクライアントを作成します
	client, err := rtmp.DialContext(context.Background(), serverURL)
	if err != nil {
		log.Fatal("Failed to connect to RTMP server:", err)
	}
	defer client.Close()

	// 映像ファイルを開きます
	videoFile, err := os.Open(video)
	if err != nil {
		log.Fatal("Failed to open video file:", err)
	}
	defer videoFile.Close()

	// ビデオストリームを作成します
	videoStream, err := client.CreateStream()
	if err != nil {
		log.Fatal("Failed to create video stream:", err)
	}

	// 映像データを送信します
	go func() {
		buffer := make([]byte, 1024)
		for {
			n, err := videoFile.Read(buffer)
			if err != nil {
				break
			}

			err = videoStream.WriteVideo(0, buffer[:n], rtmp.VideoTypeAVC)
			if err != nil {
				log.Println("Failed to write video:", err)
				break
			}
		}

		videoStream.Close()
	}()

	// Ctrl+Cが押されたら終了します
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt)
	<-c
}
