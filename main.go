package main

import (
    "fmt"
    "os"
    "math"
)

func hitSphere(center Point3, radius float64, r Ray) float64 {
    oc := center.Sub(r.Origin)
    a  := r.Direction.LengthSquared()       // d·d == |d|²
    h  := Dot(r.Direction, oc)              // simplified — see book
    c  := oc.LengthSquared() - radius*radius
    discriminant := h*h - a*c
    if discriminant < 0 {
        return -1.0
    }
    return (h - math.Sqrt(discriminant)) / a    // closer of the two roots
}

func rayColor(r Ray, world Hittable) Color {
    var rec HitRecord
    if world.Hit(r, 0, math.MaxFloat64, &rec) {
        return rec.Normal.Add(NewVec3(1, 1, 1)).Scale(0.5)
    }
    unitDir := r.Direction.Unit()
    a := 0.5 * (unitDir.Y + 1.0)
    return NewVec3(1, 1, 1).Scale(1.0-a).
        Add(NewVec3(0.5, 0.7, 1.0).Scale(a))
}

func main() {
    // World
    var world HittableList
    world.Add(Sphere{Center: NewVec3(0, 0, -1),     Radius: 0.5})
    world.Add(Sphere{Center: NewVec3(0, -100.5, -1), Radius: 100})  // the "ground"
    // Image
    const aspectRatio = 16.0 / 9.0
    imageWidth  := 400
    imageHeight := int(float64(imageWidth) / aspectRatio)
    if imageHeight < 1 { imageHeight = 1 }

    // Camera
    focalLength    := 1.0
    viewportHeight := 2.0
    viewportWidth  := viewportHeight * float64(imageWidth) / float64(imageHeight)
    cameraCenter   := NewVec3(0, 0, 0)

    // Vectors across the viewport edges
    viewportU := NewVec3(viewportWidth, 0, 0)
    viewportV := NewVec3(0, -viewportHeight, 0) // negative — Y is flipped

    // Per-pixel deltas
    pixelDeltaU := viewportU.Div(float64(imageWidth))
    pixelDeltaV := viewportV.Div(float64(imageHeight))

    // Top-left pixel location
    viewportUL := cameraCenter.
        Sub(NewVec3(0, 0, focalLength)).
        Sub(viewportU.Div(2)).
        Sub(viewportV.Div(2))
    pixel00 := viewportUL.Add(pixelDeltaU.Add(pixelDeltaV).Scale(0.5))

    // Render
    fmt.Printf("P3\n%d %d\n255\n", imageWidth, imageHeight)
    for j := 0; j < imageHeight; j++ {
        fmt.Fprintf(os.Stderr, "\rScanlines remaining: %d ", imageHeight-j)
        for i := 0; i < imageWidth; i++ {
            pixelCenter := pixel00.
                Add(pixelDeltaU.Scale(float64(i))).
                Add(pixelDeltaV.Scale(float64(j)))
            rayDir := pixelCenter.Sub(cameraCenter)
            r := Ray{Origin: cameraCenter, Direction: rayDir}

            rayColor(r, world).WriteColor(os.Stdout)
        }
    }
    fmt.Fprintln(os.Stderr, "\nDone.")
}