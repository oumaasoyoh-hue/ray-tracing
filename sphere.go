package main

import "math"

type Sphere struct {
    Center Point3
    Radius float64
    Mat    Material
}

func (s Sphere) Hit(r Ray, tMin, tMax float64, rec *HitRecord) bool {
    oc := s.Center.Sub(r.Origin)
    a  := r.Direction.LengthSquared()
    h  := Dot(r.Direction, oc)
    c  := oc.LengthSquared() - s.Radius*s.Radius
    discriminant := h*h - a*c
    if discriminant < 0 {
        return false
    }
    sqrtd := math.Sqrt(discriminant)
    // Find the nearest t in (tMin, tMax)
    root := (h - sqrtd) / a
    if root <= tMin || tMax <= root {
        root = (h + sqrtd) / a
        if root <= tMin || tMax <= root {
            return false
        }
    }
    rec.T = root
    rec.P = r.At(root)
    outwardNormal := rec.P.Sub(s.Center).Div(s.Radius)
    rec.SetFaceNormal(r, outwardNormal)
    rec.Mat = s.Mat
    return true
}