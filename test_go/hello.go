package main

import "fmt"

type Server struct{ port int }

func (s *Server) Start() {
	s.listen()
}

func (s *Server) listen() {
	fmt.Println("listening")
}

func main() {
	s := &Server{port: 80}
	s.Start()
}