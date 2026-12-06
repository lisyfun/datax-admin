package crypto

import (
	"bytes"
	"crypto/aes"
	"encoding/base64"
	"testing"
	"time"
)

func TestPKCS7Unpad(t *testing.T) {
	t.Run("valid padding lengths 1..16", func(t *testing.T) {
		for padLen := 1; padLen <= aes.BlockSize; padLen++ {
			plain := bytes.Repeat([]byte{'A'}, aes.BlockSize-padLen)
			padded := pkcs7Pad(plain, aes.BlockSize)
			if len(padded)%aes.BlockSize != 0 {
				t.Fatalf("padLen=%d: padded length %d not multiple of block size", padLen, len(padded))
			}
			got, err := pkcs7Unpad(padded)
			if err != nil {
				t.Fatalf("padLen=%d: unexpected error: %v", padLen, err)
			}
			if !bytes.Equal(got, plain) {
				t.Fatalf("padLen=%d: got %q, want %q", padLen, got, plain)
			}
		}
	})

	cases := []struct {
		name string
		data []byte
	}{
		{name: "empty", data: nil},
		{name: "not block multiple", data: []byte{1, 2, 3, 1}},
		{name: "zero padding byte", data: append(bytes.Repeat([]byte{'x'}, 15), 0x00)},
		{name: "padding greater than block size", data: append(bytes.Repeat([]byte{'x'}, 31), 0x11)},
		{name: "corrupted padding byte", data: append(bytes.Repeat([]byte{'x'}, 13), 0x02, 0x03, 0x03)},
		{name: "single bad byte in full block padding", data: append([]byte{0x10, 0x0f}, bytes.Repeat([]byte{0x10}, 14)...)},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := pkcs7Unpad(tc.data); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestCryptoManagerEncryptDecrypt(t *testing.T) {
	key := "0123456789abcdef0123456789abcdef"
	cm, err := NewCryptoManager(&CryptoConfig{SecretKey: key})
	if err != nil {
		t.Fatalf("NewCryptoManager failed: %v", err)
	}

	inputs := []string{
		"",
		"a",
		"0123456789abcdef",
		`{"username":"admin","password":"secret"}`,
	}

	for _, in := range inputs {
		enc, err := cm.EncryptString(in)
		if err != nil {
			t.Fatalf("EncryptString(%q) failed: %v", in, err)
		}
		dec, err := cm.DecryptString(enc)
		if err != nil {
			t.Fatalf("DecryptString(%q) failed: %v", in, err)
		}
		if dec != in {
			t.Fatalf("round-trip mismatch: got %q, want %q", dec, in)
		}
	}

	// Only IV without ciphertext block must fail
	ivOnly := base64.StdEncoding.EncodeToString(make([]byte, aes.BlockSize))
	if _, err := cm.Decrypt(ivOnly); err == nil {
		t.Fatalf("expected error for IV-only ciphertext")
	}

	// EncryptResponse / DecryptRequest round-trip
	resp, err := cm.EncryptResponse(map[string]any{"ok": true})
	if err != nil {
		t.Fatalf("EncryptResponse failed: %v", err)
	}
	plain, err := cm.DecryptRequest(resp["data"].(string), resp["timestamp"].(int64), resp["signature"].(string))
	if err != nil {
		t.Fatalf("DecryptRequest failed: %v", err)
	}
	if string(plain) != `{"ok":true}` {
		t.Fatalf("unexpected decrypted response: %s", string(plain))
	}

	// Expired timestamp must fail verification
	oldTS := time.Now().Add(-10 * time.Minute).Unix()
	oldSig := cm.GenerateSignature(resp["data"].(string), oldTS)
	if cm.VerifySignature(resp["data"].(string), oldTS, oldSig) {
		t.Fatalf("expected expired signature to be rejected")
	}
}
