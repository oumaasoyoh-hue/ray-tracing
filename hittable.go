package main

// HitRecord captures everything we want to know about a ray-surface intersection.
type HitRecord struct {
    P         Point3   // hit point
    Normal    Vec3     // surface normal at hit point (unit length)
    T         float64  // ray parameter at hit
    FrontFace bool     // true if ray hit the outside of the surface
    Mat       Material // added in module 7 — leave nil for now
}

// SetFaceNormal makes Normal point against the incoming ray.
func (rec *HitRecord) SetFaceNormal(r Ray, outwardNormal Vec3) {
    rec.FrontFace = Dot(r.Direction, outwardNormal) < 0
    if rec.FrontFace {
        rec.Normal = outwardNormal
    } else {
        rec.Normal = outwardNormal.Neg()
    }
}

// Hittable is anything a ray can intersect.
type Hittable interface {
    Hit(r Ray, tMin, tMax float64, rec *HitRecord) bool
}

// HittableList itself satisfies Hittable.
type HittableList struct {
    Objects []Hittable
}

func (hl *HittableList) Add(o Hittable) { hl.Objects = append(hl.Objects, o) }

func (hl HittableList) Hit(r Ray, tMin, tMax float64, rec *HitRecord) bool {
    var tempRec HitRecord
    hitAnything := false
    closest := tMax
    for _, obj := range hl.Objects {
        if obj.Hit(r, tMin, closest, &tempRec) {
            hitAnything = true
            closest = tempRec.T
            *rec = tempRec
        }
    }
    return hitAnything
}