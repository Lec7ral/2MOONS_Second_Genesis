// Package push implementa Web Push (RFC 8188 / aes128gcm) con autenticación
// VAPID (RFC 8292) usando solo la biblioteca estándar de Go.
package push

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const recordSize = 4096

// ErrGone indica que el endpoint de suscripción ha caducado (404/410).
var ErrGone = errors.New("suscripción push caducada")

// Subscription son las claves públicas que entrega el navegador al suscribirse.
type Subscription struct {
	Endpoint string `json:"endpoint"`
	P256DH   string `json:"p256dh"`
	Auth     string `json:"auth"`
}

// Manager guarda las claves VAPID del servidor.
type Manager struct {
	private *ecdsa.PrivateKey
	public  []byte // punto P-256 sin comprimir (65 bytes)
	subject string
	client  *http.Client
}

func b64(data []byte) string { return base64.RawURLEncoding.EncodeToString(data) }

// NewManager carga la clave privada VAPID en base64url (32 bytes, escalar D) o
// genera una nueva si está vacía (entorno de desarrollo).
func NewManager(privateB64, subject string) (*Manager, error) {
	var priv *ecdsa.PrivateKey
	if strings.TrimSpace(privateB64) != "" {
		d, err := base64.RawURLEncoding.DecodeString(strings.TrimSpace(privateB64))
		if err != nil || len(d) != 32 {
			return nil, fmt.Errorf("VAPID_PRIVATE_KEY inválida: se esperan 32 bytes en base64url")
		}
		curve := elliptic.P256()
		x, y := curve.ScalarBaseMult(d)
		priv = &ecdsa.PrivateKey{PublicKey: ecdsa.PublicKey{Curve: curve, X: x, Y: y}, D: new(big.Int).SetBytes(d)}
	} else {
		var err error
		priv, err = ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		if err != nil {
			return nil, err
		}
	}
	if subject == "" {
		subject = "mailto:admin@local"
	}
	return &Manager{
		private: priv,
		public:  elliptic.Marshal(elliptic.P256(), priv.X, priv.Y),
		subject: subject,
		client:  &http.Client{Timeout: 10 * time.Second},
	}, nil
}

// PublicKey devuelve la clave pública VAPID en base64url para PushManager.subscribe().
func (m *Manager) PublicKey() string { return b64(m.public) }

func hkdfExtract(secret, salt []byte) []byte {
	mac := hmac.New(sha256.New, salt)
	mac.Write(secret)
	return mac.Sum(nil)
}

func hkdfExpand(prk, info []byte, length int) ([]byte, error) {
	out := make([]byte, 0, length)
	var prev []byte
	for i := byte(1); len(out) < length; i++ {
		mac := hmac.New(sha256.New, prk)
		mac.Write(prev)
		mac.Write(info)
		mac.Write([]byte{i})
		prev = mac.Sum(nil)
		out = append(out, prev...)
	}
	return out[:length], nil
}

// Encrypt cifra el mensaje JSON según RFC 8188 (aes128gcm) para el suscriptor.
func Encrypt(payload []byte, p256dhB64, authB64 string) ([]byte, error) {
	uaPubBytes, err := base64.RawURLEncoding.DecodeString(p256dhB64)
	if err != nil {
		return nil, fmt.Errorf("p256dh inválida: %w", err)
	}
	authSecret, err := base64.RawURLEncoding.DecodeString(authB64)
	if err != nil {
		return nil, fmt.Errorf("auth inválida: %w", err)
	}
	curve := elliptic.P256()
	x, y := elliptic.Unmarshal(curve, uaPubBytes)
	if x == nil {
		return nil, fmt.Errorf("clave pública del suscriptor inválida")
	}
	ephemeral, err := ecdsa.GenerateKey(curve, rand.Reader)
	if err != nil {
		return nil, err
	}
	ephPub := elliptic.Marshal(curve, ephemeral.X, ephemeral.Y)
	sharedX, _ := curve.ScalarMult(x, y, ephemeral.D.Bytes())
	shared := sharedX.FillBytes(make([]byte, 32))

	prkKey := hkdfExtract(shared, authSecret)
	info := append([]byte("WebPush: info\x00"), uaPubBytes...)
	info = append(info, ephPub...)
	ikm, err := hkdfExpand(prkKey, info, 32)
	if err != nil {
		return nil, err
	}
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return nil, err
	}
	prk := hkdfExtract(ikm, salt)
	cek, err := hkdfExpand(prk, []byte("Content-Encoding: aes128gcm\x00"), 16)
	if err != nil {
		return nil, err
	}
	nonce, err := hkdfExpand(prk, []byte("Content-Encoding: nonce\x00"), 12)
	if err != nil {
		return nil, err
	}

	header := make([]byte, 0, 21+len(ephPub))
	header = append(header, salt...)
	header = binary.BigEndian.AppendUint32(header, recordSize)
	header = append(header, byte(len(ephPub)))
	header = append(header, ephPub...)

	block, err := aes.NewCipher(cek)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	plain := append(append([]byte{}, payload...), 0x02) // registro final
	ciphertext := gcm.Seal(nil, nonce, plain, header)
	return append(header, ciphertext...), nil
}

func (m *Manager) vapidToken(aud string) (string, error) {
	header, _ := json.Marshal(map[string]string{"typ": "JWT", "alg": "ES256"})
	payload, _ := json.Marshal(map[string]any{
		"aud": aud,
		"exp": time.Now().Add(12 * time.Hour).Unix(),
		"sub": m.subject,
	})
	signingInput := b64(header) + "." + b64(payload)
	digest := sha256.Sum256([]byte(signingInput))
	r, s, err := ecdsa.Sign(rand.Reader, m.private, digest[:])
	if err != nil {
		return "", err
	}
	sig := make([]byte, 64)
	r.FillBytes(sig[:32])
	s.FillBytes(sig[32:])
	return signingInput + "." + b64(sig), nil
}

// Send entrega una notificación cifrada al endpoint del navegador.
func (m *Manager) Send(ctx context.Context, sub Subscription, payload []byte) error {
	u, err := url.Parse(sub.Endpoint)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") {
		return fmt.Errorf("endpoint push inválido")
	}
	token, err := m.vapidToken(u.Scheme + "://" + u.Host)
	if err != nil {
		return err
	}
	body, err := Encrypt(payload, sub.P256DH, sub.Auth)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, sub.Endpoint, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "vapid t="+token+", k="+m.PublicKey())
	req.Header.Set("Content-Encoding", "aes128gcm")
	req.Header.Set("Content-Type", "application/octet-stream")
	req.Header.Set("TTL", "60")
	req.Header.Set("Urgency", "high")
	res, err := m.client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode == 404 || res.StatusCode == 410 {
		return ErrGone
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return fmt.Errorf("push endpoint respondió %d", res.StatusCode)
	}
	return nil
}
