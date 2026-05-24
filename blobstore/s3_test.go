package blobstore

import "testing"

// blobstoreEnvVars lists every environment variable ConfigFromEnv reads,
// so tests can clear them and assert behavior in isolation.
var blobstoreEnvVars = []string{
	"BLOBSTORE_ENDPOINT", "DATASET_S3_ENDPOINT",
	"BLOBSTORE_REGION", "DATASET_S3_REGION",
	"BLOBSTORE_ACCESS_KEY", "DATASET_S3_ACCESS_KEY", "AWS_ACCESS_KEY_ID",
	"BLOBSTORE_SECRET_KEY", "DATASET_S3_SECRET_KEY", "AWS_SECRET_ACCESS_KEY",
	"BLOBSTORE_BUCKET", "DATASET_S3_BUCKET",
}

// clearBlobstoreEnv unsets all known vars for the duration of the test via
// t.Setenv (which restores originals on cleanup).
func clearBlobstoreEnv(t *testing.T) {
	t.Helper()
	for _, k := range blobstoreEnvVars {
		t.Setenv(k, "")
	}
}

func TestConfigFromEnvCanonical(t *testing.T) {
	clearBlobstoreEnv(t)
	t.Setenv("BLOBSTORE_ENDPOINT", "http://garage:3900")
	t.Setenv("BLOBSTORE_REGION", "eu-west-1")
	t.Setenv("BLOBSTORE_ACCESS_KEY", "AK")
	t.Setenv("BLOBSTORE_SECRET_KEY", "SK")

	cfg := ConfigFromEnv("datasets")
	if cfg.Endpoint != "http://garage:3900" {
		t.Errorf("Endpoint = %q, want http://garage:3900", cfg.Endpoint)
	}
	if cfg.Region != "eu-west-1" {
		t.Errorf("Region = %q, want eu-west-1", cfg.Region)
	}
	if cfg.Bucket != "datasets" {
		t.Errorf("Bucket = %q, want datasets (caller-supplied)", cfg.Bucket)
	}
	if cfg.AccessKey != "AK" || cfg.SecretKey != "SK" {
		t.Errorf("creds = %q/%q, want AK/SK", cfg.AccessKey, cfg.SecretKey)
	}
}

func TestConfigFromEnvDefaultRegion(t *testing.T) {
	clearBlobstoreEnv(t)
	t.Setenv("BLOBSTORE_ENDPOINT", "http://minio:9000")

	cfg := ConfigFromEnv("dr-uploads")
	if cfg.Region != "us-east-1" {
		t.Errorf("Region = %q, want default us-east-1", cfg.Region)
	}
	if cfg.Bucket != "dr-uploads" {
		t.Errorf("Bucket = %q, want dr-uploads", cfg.Bucket)
	}
}

func TestConfigFromEnvCredentialFallbacks(t *testing.T) {
	clearBlobstoreEnv(t)
	// Canonical keys unset; AWS_* should be picked up.
	t.Setenv("AWS_ACCESS_KEY_ID", "aws-ak")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "aws-sk")

	cfg := ConfigFromEnv("datasets")
	if cfg.AccessKey != "aws-ak" {
		t.Errorf("AccessKey = %q, want aws-ak (AWS fallback)", cfg.AccessKey)
	}
	if cfg.SecretKey != "aws-sk" {
		t.Errorf("SecretKey = %q, want aws-sk (AWS fallback)", cfg.SecretKey)
	}
}

func TestConfigFromEnvLegacyDatasetFallbacks(t *testing.T) {
	clearBlobstoreEnv(t)
	t.Setenv("DATASET_S3_ENDPOINT", "http://legacy:9000")
	t.Setenv("DATASET_S3_REGION", "ap-south-1")
	t.Setenv("DATASET_S3_ACCESS_KEY", "legacy-ak")
	t.Setenv("DATASET_S3_SECRET_KEY", "legacy-sk")
	t.Setenv("DATASET_S3_BUCKET", "legacy-bucket")

	cfg := ConfigFromEnv("")
	if cfg.Endpoint != "http://legacy:9000" {
		t.Errorf("Endpoint = %q, want legacy fallback", cfg.Endpoint)
	}
	if cfg.Region != "ap-south-1" {
		t.Errorf("Region = %q, want ap-south-1", cfg.Region)
	}
	if cfg.Bucket != "legacy-bucket" {
		t.Errorf("Bucket = %q, want legacy-bucket (DATASET_S3_BUCKET when caller passes \"\")", cfg.Bucket)
	}
	if cfg.AccessKey != "legacy-ak" || cfg.SecretKey != "legacy-sk" {
		t.Errorf("creds = %q/%q, want legacy-ak/legacy-sk", cfg.AccessKey, cfg.SecretKey)
	}
}

func TestConfigFromEnvCanonicalBeatsLegacy(t *testing.T) {
	clearBlobstoreEnv(t)
	t.Setenv("BLOBSTORE_ENDPOINT", "http://canonical:9000")
	t.Setenv("DATASET_S3_ENDPOINT", "http://legacy:9000")
	t.Setenv("BLOBSTORE_ACCESS_KEY", "canonical-ak")
	t.Setenv("DATASET_S3_ACCESS_KEY", "legacy-ak")
	t.Setenv("AWS_ACCESS_KEY_ID", "aws-ak")

	cfg := ConfigFromEnv("datasets")
	if cfg.Endpoint != "http://canonical:9000" {
		t.Errorf("Endpoint = %q, want canonical to win over legacy", cfg.Endpoint)
	}
	if cfg.AccessKey != "canonical-ak" {
		t.Errorf("AccessKey = %q, want canonical to win over legacy/AWS", cfg.AccessKey)
	}
}

func TestConfigFromEnvCallerBucketBeatsEnv(t *testing.T) {
	clearBlobstoreEnv(t)
	t.Setenv("BLOBSTORE_BUCKET", "env-bucket")

	cfg := ConfigFromEnv("explicit-bucket")
	if cfg.Bucket != "explicit-bucket" {
		t.Errorf("Bucket = %q, want caller-supplied to win over BLOBSTORE_BUCKET", cfg.Bucket)
	}
}

func TestFirstEnv(t *testing.T) {
	clearBlobstoreEnv(t)
	t.Setenv("BLOBSTORE_REGION", "")
	t.Setenv("DATASET_S3_REGION", "fallback-region")

	if got := firstEnv("BLOBSTORE_REGION", "DATASET_S3_REGION"); got != "fallback-region" {
		t.Errorf("firstEnv = %q, want fallback-region (skips empty)", got)
	}
	if got := firstEnv("BLOBSTORE_REGION"); got != "" {
		t.Errorf("firstEnv on all-empty = %q, want empty", got)
	}
}
