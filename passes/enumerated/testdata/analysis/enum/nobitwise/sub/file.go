package sub

const (
	H0 = 0 + 0  // want H0:"^constantvalue:--$"
	H1 = 0 + ^0 // want H1:"^constantvalue:b-$"
)
