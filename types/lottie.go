package types

type Animation struct {
	V       string        `json:"v"`       // Lottie version
	Fr      int           `json:"fr"`      // Frame rate
	IP      int           `json:"ip"`      // In point
	Op      int           `json:"op"`      // Out point
	W       int           `json:"w"`       // Width
	H       int           `json:"h"`       // Height
	Nm      string        `json:"nm"`      // Name
	Ddd     int           `json:"ddd"`     // 3D flag
	Assets  []Asset       `json:"assets"`  // Assets
	Layers  []Layer       `json:"layers"`  // Layers
	Markers []interface{} `json:"markers"` // Markers
	Props   struct{}      `json:"props"`   // Props
}

type Asset struct {
	ID     string  `json:"id"`
	W      int     `json:"w,omitempty"`
	H      int     `json:"h,omitempty"`
	T      string  `json:"t,omitempty"`
	U      string  `json:"u,omitempty"`
	P      string  `json:"p,omitempty"`
	E      int     `json:"e,omitempty"`
	Layers []Layer `json:"layers,omitempty"`
}

type Layer struct {
	Ddd   int       `json:"ddd"`
	Ind   int       `json:"ind"`
	Ty    int       `json:"ty"` // Layer type
	Nm    string    `json:"nm"`
	Cl    string    `json:"cl,omitempty"`
	RefID string    `json:"refId,omitempty"`
	Sr    int       `json:"sr"`
	Ks    Transform `json:"ks"`
	Ao    int       `json:"ao,omitempty"`
	W     int       `json:"w,omitempty"`
	H     int       `json:"h,omitempty"`
	IP    int       `json:"ip"`
	Op    int       `json:"op"`
	St    int       `json:"st"`
	Bm    int       `json:"bm"`
	Sc    string    `json:"sc,omitempty"`
}

type Transform struct {
	O TransformProperty `json:"o"` // Opacity
	R TransformProperty `json:"r"` // Rotation
	P TransformProperty `json:"p"` // Position
	A TransformProperty `json:"a"` // Anchor point
	S TransformProperty `json:"s"` // Scale
}

type TransformProperty struct {
	A  int         `json:"a"`
	K  interface{} `json:"k"` // Can be int, []int, or float64
	Ix int         `json:"ix,omitempty"`
	L  int         `json:"l,omitempty"`
}
