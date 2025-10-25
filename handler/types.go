package handler 

type UploadResponse struct {
	Success  bool   `json:"success"`
	Message  string `json:"message"`
	Filename string `json:"filename,omitempty"`
	Size     int64  `json:"size,omitempty"`
}

type VideoInfo struct {
	Filename string `json:"filename"`
	Size     int64  `json:"size"`
}

type ListResponse struct {
	Success bool        `json:"success"`
	Videos  []VideoInfo `json:"videos"`
	Count   int         `json:"count"`
}

type DeleteResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}