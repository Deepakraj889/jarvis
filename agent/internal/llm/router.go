package llm

type Router struct {
	profiles []EndpointProfile
}

func NewRouter(profiles []EndpointProfile) *Router {
	return &Router{profiles: profiles}
}

func (r *Router) Select(purpose string) *EndpointProfile {
	if len(r.profiles) == 0 {
		return nil
	}

	for _, p := range r.profiles {
		if p.Purpose == purpose {
			cp := p
			return &cp
		}
	}

	for _, p := range r.profiles {
		if p.Type == "reasoning" && purpose == "reasoning" {
			cp := p
			return &cp
		}
		if p.Type == "fast" && purpose == "fast" {
			cp := p
			return &cp
		}
	}

	if purpose == "coding" {
		var best *EndpointProfile
		for _, p := range r.profiles {
			if best == nil || p.Latency < best.Latency {
				cp := p
				best = &cp
			}
		}
		if best != nil {
			return best
		}
	}

	cp := r.profiles[0]
	return &cp
}

func (r *Router) Profiles() []EndpointProfile {
	return r.profiles
}
