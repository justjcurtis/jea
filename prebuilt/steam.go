package prebuilt

import (
	"github.com/justjcurtis/jea/lib"
	"math"
	"math/rand"
	"time"
)

type Steam struct {
	lib.Particles
}

func updateFunc(p *lib.Particles) {
	currentTime := time.Now().UnixNano() / int64(time.Millisecond)
	deltaMs := currentTime - p.LastTime
	for i := range p.Particles {
		particle := &p.Particles[i]
		if particle.TTL <= 0 {
			continue // skip expired particles
		}
		// Update position based on velocity
		particle.X += particle.VX * float64(deltaMs) / 1000.0
		particle.Y += particle.VY * float64(deltaMs) / 1000.0

		// Decrease TTL
		particle.TTL -= deltaMs
	}
}

func densityFunc(particleCount int64) rune {
	contrast := 1.5
	value := math.Pow(float64(particleCount)/contrast, contrast) // Adjust exponent to control density scaling
	switch {
	case value < 4:
		return ' ' // empty
	case value < 8:
		return '░' // light shade
	case value < 16:
		return '▒' // medium shade
	case value < 32:
		return '▓' // dark shade
	default:
		return '█' // full block
	}
}

func NewSteam(width, height, maxCount int) *Steam {
	options := lib.ParticleOptions{
		Width:    float64(width),
		Height:   float64(height),
		MaxSpeed: 1.5,
		MaxTTL:   10000,
		MaxCount: maxCount,
	}

	return &Steam{
		Particles: *lib.NewParticles(options, updateFunc, densityFunc),
	}
}

func randomGaussianFloat(mean, stddev float64) float64 {
	u1 := rand.Float64()
	u2 := rand.Float64()
	z0 := math.Sqrt(-2.0*math.Log(u1)) * math.Cos(2.0*math.Pi*u2)
	return z0*stddev + mean
}

func (s *Steam) AddNParticle(n int) {
	stddev := s.Options.Width / 5.0
	mean := 17.0
	for i := 0; i < n; i++ {
		x := randomGaussianFloat(mean, stddev)
		if x < 0 {
			x = 0
		} else if x >= s.Options.Width {
			x = s.Options.Width - 1
		}
		y := 0.0
		xvariance := 5.0
		vx := ((rand.Float64()*s.Options.MaxSpeed*((10.0-xvariance)/10.0) + rand.Float64()*s.Options.MaxSpeed*(xvariance/10.0)) * 2.0) - s.Options.MaxSpeed/2 // horizontal velocity is positive, steam rises
		yvariance := 5.0
		vy := rand.Float64()*s.Options.MaxSpeed*((10.0-yvariance)/10.0) + rand.Float64()*s.Options.MaxSpeed*(yvariance/10.0) // steam rises, so vertical velocity is negative
		minttl := s.Options.MaxTTL / 2                                                                                       // minimum TTL is 1/10th of max TTL
		ttl := rand.Int63n(s.Options.MaxTTL-minttl) + minttl                                                                 // random TTL between 1 second and max TTL

		s.AddParticle(x, y, vx, vy, ttl)
	}
}

func (s *Steam) Init() {
	s.LastTime = time.Now().UnixNano() / int64(time.Millisecond)
	s.UpdateCount = 0
	s.Particles.Particles = make([]lib.Particle, 0, s.Options.MaxCount)
	s.AddNParticle(s.Options.MaxCount) // Initial particles
}

func (s *Steam) Update() {
	missingParticles := s.Options.MaxCount - len(s.Particles.Particles)
	if missingParticles > 0 {
		s.AddNParticle(missingParticles)
	}
	s.Particles.Update()
}
