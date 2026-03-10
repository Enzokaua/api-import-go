package dtos

type RegistrationFormDto struct {
	ID           string           `xml:"id" binding:"false"`
	Plate        string           `xml:"plate" binding:"false"`
	Year         string           `xml:"year" binding:"required"`
	Model        string           `xml:"model" binding:"required"`
	Automaker    string           `xml:"automaker" binding:"required"`
	Transmission TransmissionType `xml:"transmission" binding:"required"`
}
