package Caldera

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"sync/atomic"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type RACPRequest struct {
	AccountID    string `json:"account_id"`
	ExchangeCode string `json:"exchange_code"`
	TestMode     bool   `json:"test_mode"`
	EpicApp      string `json:"epic_app"`
	Nvidia       bool   `json:"nvidia"`
	Luna         bool   `json:"luna"`
	Salmon       bool   `json:"salmon"`
	GDKMode      bool   `json:"gdk_mode"`
}

type RACPResponse struct {
	Provider     string `json:"provider"`
	JWT          string `json:"jwt"`
	DeploymentID string `json:"deployment_id"`
	SandboxID    string `json:"sandbox_id"`
}

type CalderaGUIDs map[string]string

type CalderaConfig struct {
	Version string `json:"version"`
}

var (
	JWTSecret        string
	CalderaGenerated atomic.Int64
	CalderaVersion   string
	CalderaGUIDMap   CalderaGUIDs
)

func RegisterRACP() error {
	version := os.Getenv("CALDERA_VERSION")
	if version == "" {
		return fmt.Errorf("CALDERA_VERSION is not configured in .env")
	}

	guidsData, err := os.ReadFile("./guids.json")
	if err != nil {
		return err
	}

	var guids CalderaGUIDs

	if err := json.Unmarshal(guidsData, &guids); err != nil {
		return err
	}

	if guids[version] == "" {
		return fmt.Errorf("no caldera GUID configured for version %s", version)
	}

	CalderaVersion = version
	CalderaGUIDMap = guids
	JWTSecret = uuid.NewString()

	http.HandleFunc("POST /caldera/api/v1/launcher/racp", RACP)

	return nil
}

func RACP(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}

	var request RACPRequest

	if err := json.Unmarshal(body, &request); err != nil {
		log.Println(err)
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}

	caldera, err := CreateCaldera(request.AccountID)
	if err != nil {
		log.Println(err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	response := RACPResponse{
		Provider:     "none",
		JWT:          caldera,
		DeploymentID: "62a9473a2dca46b29ccf17577fcf42d7",
		SandboxID:    "fn",
	}

	SetProperHeaders(w)

	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Println(err)
	}
}

func SetProperHeaders(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("CF-Cache-Status", "DYNAMIC")
	w.Header().Set("X-Epic-Correlation-Id", uuid.NewString())
}

func CreateCaldera(AccountID string) (string, error) {
	if JWTSecret == "" {
		return "", fmt.Errorf("caldera JWT secret has not been initialized")
	}

	calderaGUID := CalderaGUIDMap[CalderaVersion]
	if calderaGUID == "" {
		return "", fmt.Errorf("caldera GUID not found for version %s", CalderaVersion)
	}

	generated := CalderaGenerated.Add(1)

	claims := jwt.MapClaims{
		"account_id":  AccountID,
		"generated":   generated,
		"calderaGuid": calderaGUID,
		"acProvider":  "none",
		"notes":       "",
		"fallback":    false,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	signedToken, err := token.SignedString([]byte(JWTSecret))
	if err != nil {
		return "", err
	}

	return signedToken, nil
}
