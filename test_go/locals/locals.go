package locals

type Server struct{}

func (s *Server) Start() {}

type Holder struct{ srv *Server }

func (h *Holder) run() { h.srv.Start() }

func demo(a *Server, x any) {
	s1 := &Server{}
	s2 := Server{}
	var s3 Server
	s4 := x.(*Server)
	a.Start()
	s1.Start()
	s2.Start()
	s3.Start()
	s4.Start()
}