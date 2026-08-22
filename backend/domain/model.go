package domain

type Pond struct {
	ID              string  `json:"id"`
	Name            string  `json:"name"`
	Species         string  `json:"species"`
	DissolvedOxygen float64 `json:"dissolvedOxygen"`
	PH              float64 `json:"ph"`
	WaterState      string  `json:"waterState"`
	Intervention    string  `json:"intervention"`
}

type InterventionRequest struct {
	Action string `json:"action"`
}
