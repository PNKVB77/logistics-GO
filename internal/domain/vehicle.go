package domain

type Vehicle struct {
	ID           int     `json:"id" db:"id"`
	ModelName    string  `json:"model_name" db:"model_name"`
	PlateNumber  string  `json:"plate_number" db:"plate_number"`
	CapacityTons float64 `json:"capacity_tons" db:"capacity_tons"`
	MinLicence   string  `json:"min_licence" db:"min_licence"`
	Status       string  `json:"status" db:"status"`
}
