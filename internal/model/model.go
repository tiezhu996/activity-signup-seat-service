package model

type Event struct {
	ID       string
	Quota    int
	Signups  int
}

func CanSignup(quota, signups int) bool {
	return signups <= quota
}
