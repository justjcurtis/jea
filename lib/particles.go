package lib

import (
	"time"
)

type Particle struct {
	X   float64
	Y   float64
	VX  float64
	VY  float64
	TTL int64
}

func NewParticle(x, y, vx, vy float64, ttl int64) *Particle {
	return &Particle{
		X:   x,
		Y:   y,
		VX:  vx,
		VY:  vy,
		TTL: ttl,
	}
}

type ParticleOptions struct {
	Width    float64
	Height   float64
	MaxSpeed float64
	MaxTTL   int64
	MaxCount int
}

type UpdateFunc func(p *Particles)
type DensityFunc func(count int64) rune

type Particles struct {
	Particles   []Particle
	Options     ParticleOptions
	UpdateFunc  UpdateFunc
	DensityFunc DensityFunc
	LastTime    int64
	UpdateCount uint64
}

func getIndex(x, y, width float64) int {
	if x < 0 || y < 0 {
		return -1
	}
	if x >= width || y >= width {
		return -1
	}
	return int(y)*int(width) + int(x)
}

func NewParticles(Options ParticleOptions, UpdateFunc UpdateFunc, DensityFunc DensityFunc) *Particles {
	return &Particles{
		Particles:   make([]Particle, 0),
		Options:     Options,
		UpdateFunc:  UpdateFunc,
		DensityFunc: DensityFunc,
		LastTime:    0,
		UpdateCount: 0,
	}
}

func (p *Particles) AddParticle(x, y, vx, vy float64, ttl int64) {
	if len(p.Particles) >= p.Options.MaxCount {
		return
	}
	if x < 0 || y < 0 || x >= p.Options.Width || y >= p.Options.Height {
		return
	}
	if vx < -p.Options.MaxSpeed || vx > p.Options.MaxSpeed || vy < -p.Options.MaxSpeed || vy > p.Options.MaxSpeed {
		return
	}
	if ttl > p.Options.MaxTTL {
		return
	}

	particle := NewParticle(x, y, vx, vy, ttl)
	p.Particles = append(p.Particles, *particle)
}

func (p *Particles) Update() {
	p.removeExpired()
	p.UpdateFunc(p)
	p.UpdateCount++
	currentTime := time.Now().UnixNano() / int64(time.Millisecond)
	p.LastTime = currentTime
}

func (p *Particles) removeExpired() {
	currentTime := time.Now().UnixNano() / int64(time.Millisecond)
	newParticles := make([]Particle, 0, len(p.Particles))

	for _, particle := range p.Particles {
		if particle.TTL > currentTime-p.LastTime {
			newParticles = append(newParticles, particle)
		}
	}

	p.Particles = newParticles
}

func (p *Particles) Display() string {
	if len(p.Particles) == 0 {
		return ""
	}

	countMap := make([]int64, int(p.Options.Width*p.Options.Height))

	for _, particle := range p.Particles {
		if particle.X < 0 || particle.Y < 0 || particle.X >= p.Options.Width || particle.Y >= p.Options.Height {
			continue
		}
		index := getIndex(particle.X, particle.Y, p.Options.Width)
		if index < 0 || index >= len(countMap) {
			continue
		}
		countMap[index]++
	}
	result := ""
	for y := int(p.Options.Height) - 1; y >= 0; y-- {
		for x := 0; x < int(p.Options.Width); x++ {
			index := getIndex(float64(x), float64(y), p.Options.Width)
			if index < 0 || index >= len(countMap) {
				result += " "
				continue
			}
			count := countMap[index]
			result += string(p.DensityFunc(count))
		}
		result += "\n"
	}
	return result
}
