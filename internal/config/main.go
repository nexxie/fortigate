// Copyright 2025 The Prometheus Authors
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package config

import (
	"flag"
	"log"
	"os"
	"strings"

	"gopkg.in/yaml.v2"
)

type FortiExporterParameter struct {
	AuthFile      *string
	Listen        *string
	ScrapeTimeout *int
	TLSTimeout    *int
	TLSInsecure   *bool
	TlsExtraCAs   *string
	MaxBGPPaths   *int
	MaxVPNUsers   *int
}

type FortiExporterConfig struct {
	Config        map[string]TargetAuth `yaml:"config"`
	Targets       []TargetConfig        `yaml:"targets,omitempty"`
	Listen        string
	ScrapeTimeout int
	TLSTimeout    int
	TLSInsecure   bool
	TlsExtraCAs   []LocalCert
	MaxBGPPaths   int
	MaxVPNUsers   int
}

type TargetConfig struct {
	Name    string `yaml:"name"`
	Host    string `yaml:"host"`
	Profile string `yaml:"profile"`
	Token   string `yaml:"token,omitempty"`
}

type Probes struct {
	Include []string `yaml:"include,omitempty"`
	Exclude []string `yaml:"exclude,omitempty"`
}

type TargetAuth struct {
	Token  string `yaml:"token"`
	Probes Probes `yaml:"probes"`
}

type LocalCert struct {
	Path    string
	Content []byte
}

// ExpandEnvVars replaces ${var} in the string with environment variable values
func ExpandEnvVars(s string) string {
	return os.Expand(s, func(key string) string {
		if value := os.Getenv(key); value != "" {
			return value
		}
		return ""
	})
}

// UnmarshalYAML implements yaml.Unmarshaler for TargetAuth
func (t *TargetAuth) UnmarshalYAML(unmarshal func(interface{}) error) error {
	type plain TargetAuth
	var p plain
	if err := unmarshal(&p); err != nil {
		return err
	}

	// Expand environment variables in token
	p.Token = ExpandEnvVars(p.Token)

	*t = TargetAuth(p)
	return nil
}

// UnmarshalYAML implements yaml.Unmarshaler for TargetConfig
func (t *TargetConfig) UnmarshalYAML(unmarshal func(interface{}) error) error {
	type plain TargetConfig
	var p plain
	if err := unmarshal(&p); err != nil {
		return err
	}

	// Expand environment variables in host and token
	p.Host = ExpandEnvVars(p.Host)
	if p.Token != "" {
		p.Token = ExpandEnvVars(p.Token)
	}

	*t = TargetConfig(p)
	return nil
}

var (
	parameter = FortiExporterParameter{
		AuthFile:      flag.String("auth-file", "fortigate-key.yaml", "file containing the authentication map to use when connecting to a Fortigate device"),
		Listen:        flag.String("listen", ":9710", "address to listen on"),
		ScrapeTimeout: flag.Int("scrape-timeout", 30, "max seconds to allow a scrape to take"),
		TLSTimeout:    flag.Int("https-timeout", 10, "TLS Handshake timeout in seconds"),
		TLSInsecure:   flag.Bool("insecure", false, "Allow insecure certificates"),
		TlsExtraCAs:   flag.String("extra-ca-certs", "", "comma-separated files containing extra PEMs to trust for TLS connections in addition to the system trust store"),
		MaxBGPPaths:   flag.Int("max-bgp-paths", 10000, "How many BGP Paths to receive when counting routes, needs to be greater than or equal to the number of routes or metrics will not be generated"),
		MaxVPNUsers:   flag.Int("max-vpn-users", 0, "How many VPN Users to receive when counting users, needs to be greater than or equal the number of users or metrics will not be generated (0 eq. none by default)"),
	}

	savedConfig *FortiExporterConfig
)

func Init() error {
	// check if already parsed
	if savedConfig != nil {
		return nil
	}
	return ReInit()
}

func MustReInit() {
	if err := ReInit(); err != nil {
		log.Fatalf("config.ReInit failed: %+v", err)
	}
}

func ReInit() error {
	flag.Parse()

	savedConfig = &FortiExporterConfig{
		Listen:        *parameter.Listen,
		ScrapeTimeout: *parameter.ScrapeTimeout,
		TLSTimeout:    *parameter.TLSTimeout,
		TLSInsecure:   *parameter.TLSInsecure,
		MaxBGPPaths:   *parameter.MaxBGPPaths,
		MaxVPNUsers:   *parameter.MaxVPNUsers,
	}

	// parse config file
	af, err := os.ReadFile(*parameter.AuthFile)
	if err != nil {
		log.Fatalf("Failed to read API authentication map file: %v", err)
		return err
	}

	if err := yaml.Unmarshal(af, savedConfig); err != nil {
		log.Fatalf("Failed to parse API authentication map file: %v", err)
		return err
	}

	// Process targets section
	if len(savedConfig.Targets) > 0 {
		if savedConfig.Config == nil {
			savedConfig.Config = make(map[string]TargetAuth)
		}

		for _, target := range savedConfig.Targets {
			// If target has a profile, copy the profile's configuration
			if target.Profile != "" {
				if profileAuth, exists := savedConfig.Config[target.Profile]; exists {
					auth := profileAuth
					if target.Token != "" {
						auth.Token = target.Token
					}
					savedConfig.Config[target.Host] = auth
				}
			}
		}
	}

	log.Printf("Loaded %d API configurations", len(savedConfig.Config))

	// parse ExtraCAs
	for _, eca := range strings.Split(*parameter.TlsExtraCAs, ",") {
		if eca == "" {
			continue
		}

		certs, err := os.ReadFile(eca)
		if err != nil {
			log.Fatalf("Failed to read extra CA file %q: %v", eca, err)
			return err
		}

		certObject := LocalCert{
			Path:    eca,
			Content: certs,
		}
		savedConfig.TlsExtraCAs = append(savedConfig.TlsExtraCAs, certObject)
	}

	return nil
}

func GetConfig() FortiExporterConfig {
	return *savedConfig
}
