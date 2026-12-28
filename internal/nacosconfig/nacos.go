package nacosconfig

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
	"jra/internal/config"
)

type Options struct {
	Address   string
	Username  string
	Password  string
	DataID    string
	Group     string
	Namespace string
}

func FromEnv() (Options, error) {
	opts := Options{
		Address: os.Getenv("JRA_NACOS_ADDR"), Username: os.Getenv("JRA_NACOS_USERNAME"),
		Password: os.Getenv("JRA_NACOS_PASSWORD"), DataID: os.Getenv("JRA_NACOS_DATA_ID"),
		Group: os.Getenv("JRA_NACOS_GROUP"), Namespace: os.Getenv("JRA_NACOS_NAMESPACE"),
	}
	if opts.DataID == "" {
		opts.DataID = "jra"
	}
	if opts.Group == "" {
		opts.Group = "DEFAULT_GROUP"
	}
	if opts.Namespace == "" {
		opts.Namespace = "public"
	}
	if opts.Address == "" || opts.Username == "" || opts.Password == "" {
		return Options{}, errors.New("set JRA_NACOS_ADDR, JRA_NACOS_USERNAME and JRA_NACOS_PASSWORD")
	}
	return opts, nil
}

func (o Options) baseURL() (string, error) {
	address := strings.TrimRight(strings.TrimSpace(o.Address), "/")
	if !strings.Contains(address, "://") {
		address = "http://" + address
	}
	u, err := url.Parse(address)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return "", errors.New("invalid Nacos address")
	}
	path := strings.TrimRight(u.Path, "/")
	if path != "" && path != "/nacos" {
		return "", errors.New("invalid Nacos address path")
	}
	u.Path = "/nacos"
	return u.String(), nil
}

func Load(ctx context.Context, o Options) (*config.Config, error) {
	base, err := o.baseURL()
	if err != nil {
		return nil, err
	}
	if o.Username == "" || o.Password == "" || o.DataID == "" || o.Group == "" {
		return nil, errors.New("incomplete Nacos configuration")
	}
	client := &http.Client{Timeout: 10 * time.Second}
	form := url.Values{"username": {o.Username}, "password": {o.Password}}
	loginRequest, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/v1/auth/login", strings.NewReader(form.Encode()))
	if err != nil {
		return nil, errors.New("could not prepare Nacos login")
	}
	loginRequest.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	loginResponse, err := client.Do(loginRequest)
	if err != nil {
		return nil, errors.New("Nacos login request failed")
	}
	defer loginResponse.Body.Close()
	if loginResponse.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Nacos login returned HTTP %d", loginResponse.StatusCode)
	}
	var login struct {
		AccessToken string `json:"accessToken"`
	}
	if err := json.NewDecoder(io.LimitReader(loginResponse.Body, 64<<10)).Decode(&login); err != nil || login.AccessToken == "" {
		return nil, errors.New("Nacos login returned no access token")
	}
	query := url.Values{"dataId": {o.DataID}, "group": {o.Group}, "tenant": {o.Namespace}, "accessToken": {login.AccessToken}}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/v1/cs/configs?"+query.Encode(), nil)
	if err != nil {
		return nil, errors.New("could not prepare Nacos configuration request")
	}
	response, err := client.Do(request)
	if err != nil {
		return nil, errors.New("Nacos configuration request failed")
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Nacos configuration returned HTTP %d", response.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, 2<<20+1))
	if err != nil || len(data) == 0 || len(data) > 2<<20 {
		return nil, errors.New("Nacos configuration is empty or too large")
	}
	var cfg config.Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, errors.New("Nacos configuration is not valid YAML")
	}
	if cfg.Database.Driver != "mysql" || strings.TrimSpace(cfg.Database.Mysql.Dsn) == "" || cfg.HTTP.Port < 1 || cfg.HTTP.Port > 65535 {
		return nil, errors.New("Nacos configuration needs MySQL DSN and HTTP port")
	}
	return &cfg, nil
}

func LoadFromEnv(ctx context.Context) (*config.Config, error) {
	opts, err := FromEnv()
	if err != nil {
		return nil, err
	}
	return Load(ctx, opts)
}
