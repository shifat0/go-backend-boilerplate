package utils

// import (
// 	"encoding/json"
// 	"net/http"
// )

// func WriteJSONResponse(w http.ResponseWriter, statusCode int, data interface{}) {
// 	w.WriteHeader(statusCode)

// 	if data != nil {
// 		jsonData, err := json.Marshal(data)
// 		if err != nil {
// 			http.Error(w, "Failed to encode response", http.StatusInternalServerError)
// 			return
// 		}

// 		w.Write(jsonData)
// 	}
// }
