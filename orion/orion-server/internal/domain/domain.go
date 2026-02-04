package domain

type SignalingService interface {
	HandleSignaling()
}

type TURNService interface {
	Start() error
}
