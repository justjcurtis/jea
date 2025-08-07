package prebuilt

import (
	"jea/lib"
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

		// random x nudge
		nudge := rand.Float64()*0.2 - 0.1 // random nudge between -0.05 and 0.05
		particle.X += nudge
	}
}

func densityFunc(particleCount int64) rune {
	value := math.Pow(float64(particleCount)/1.2, 1.2) // Adjust the exponent to control density scaling
	switch {
	case value < 5:
		return ' ' // no visible steam
	case value < 10:
		return '`' // trace mist
	case value < 15:
		return '"' // light mist
	case value < 20:
		return ':' // light curling steam
	case value < 22:
		return ';' // light steam
	case value < 25:
		return '|' // moderate steam
	case value < 27:
		return '}' // visible steam
	case value < 30:
		return '{' // thicker steam
	case value < 35:
		return ')' // visible curling steam
	case value < 37:
		return '(' // dense mist
	case value < 40:
		return '~' // dense steam
	case value < 45:
		return '=' // thick mist
	case value < 50:
		return '$' // heavy steam
	case value < 70:
		return '#' // heavy, dense steam
	default:
		return '@' // maximum saturation
	}
}

func NewSteam(width, height, maxCount int) *Steam {
	options := lib.ParticleOptions{
		Width:    float64(width),
		Height:   float64(height),
		MaxSpeed: 4.0,
		MaxTTL:   5000,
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
		y := 0.0 // steam starts at the bottom
		maxXSpeed := 0.5
		vx := rand.Float64()*maxXSpeed - maxXSpeed/2.0                                                  // horizontal velocity can be negative or positive
		vy := rand.Float64()*s.Options.MaxSpeed*(2.0/5.0) + rand.Float64()*s.Options.MaxSpeed*(3.0/5.0) // steam rises, so vertical velocity is negative
		minttl := s.Options.MaxTTL / 10                                                                 // minimum TTL is 1/10th of max TTL
		ttl := rand.Int63n(s.Options.MaxTTL-minttl) + minttl                                            // random TTL between 1 second and max TTL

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
