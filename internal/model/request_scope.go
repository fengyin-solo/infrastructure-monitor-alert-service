package model

type RequestScope struct {
	Tenant string
	Labels []string
}

func (s *RequestScope) Reset() {
	s.Tenant = ""
	s.Labels = s.Labels[:0]
}
