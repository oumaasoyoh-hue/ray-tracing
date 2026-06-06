package main

// Material — full definition comes in module 7. Stub for now.
type Material interface {
    Scatter(rIn Ray, rec *HitRecord) (attenuation Color, scattered Ray, ok bool)
}