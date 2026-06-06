package main

import (
    "fmt"
    "os"
)
func main() {
    const imageWidth, imageHeight = 256, 256
    fmt.Printf("P3\n%d %d\n255\n", imageWidth, imageHeight)
    for j := 0; j < imageHeight; j++ {
        fmt.Fprintf(os.Stderr, "\rScanlines remaining: %d ", imageHeight-j)
        for i := 0; i < imageWidth; i++ {
            pixel := NewVec3(
                float64(i)/float64(imageWidth-1),
                float64(j)/float64(imageHeight-1),
                0,
            )
            pixel.WriteColor(os.Stdout)
        }
    }
    fmt.Fprintln(os.Stderr, "\nDone.")
}