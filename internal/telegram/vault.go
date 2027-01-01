package telegram

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"

	"github.com/gotd/td/session"
	"github.com/zalando/go-keyring"
)

const service = "CraftCloud.v2"

type Vault struct {
	mu            sync.Mutex
	Root, Account string `json:"-"`
	API           int
	Hash          string
	Data          []byte
	key           []byte
	persisted     atomic.Bool
}

func (v *Vault) LoadSession(ctx context.Context) ([]byte, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if len(v.Data) == 0 {
		return nil, session.ErrNotFound
	}
	return append([]byte{}, v.Data...), nil
}
func (v *Vault) StoreSession(ctx context.Context, data []byte) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.Data = append([]byte{}, data...)
	if v.key == nil {
		return nil
	}
	err := v.save()
	if err != nil || len(data) == 0 {
		v.persisted.Store(false)
	}
	return err
}

// Saved is also checked when the Telegram client updates a running session.
func (v *Vault) Saved() bool { return v.persisted.Load() }

func (v *Vault) Activate(account string) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	if account == "" || (v.Account != "" && account != v.Account) {
		return errors.New("账号与会话不匹配")
	}
	if len(v.Data) == 0 {
		return session.ErrNotFound
	}
	v.Account = account
	v.persisted.Store(false)
	if v.key == nil {
		// Reuse an existing key. Replacing it before committing a new file
		// would invalidate the previous login if the disk write failed.
		encoded, err := keyring.Get(service, account)
		if errors.Is(err, keyring.ErrNotFound) {
			k := make([]byte, 32)
			rand.Read(k)
			encoded = base64.StdEncoding.EncodeToString(k)
			err = keyring.Set(service, account, encoded)
		}
		if err != nil {
			return err
		}
		v.key, err = base64.StdEncoding.DecodeString(encoded)
		if err != nil {
			v.key = nil
			return err
		}
	}
	if err := v.save(); err != nil {
		v.key = nil
		return err
	}
	// Only report a saved login after the same path used at startup can
	// read back the latest session and API credentials.
	stored, err := Restore(v.Root, account)
	if err != nil || stored.API != v.API || stored.Hash != v.Hash || !bytes.Equal(stored.Data, v.Data) {
		v.key = nil
		return errors.New("无法验证登录会话")
	}
	v.persisted.Store(true)
	return nil
}
func (v *Vault) codec() (cipher.AEAD, error) {
	block, e := aes.NewCipher(v.key)
	if e != nil {
		return nil, e
	}
	return cipher.NewGCMWithRandomNonce(block)
}
func (v *Vault) path() string { return filepath.Join(v.Root, v.Account+".session") }
func (v *Vault) save() error {
	c, e := v.codec()
	if e != nil {
		return e
	}
	b, e := json.Marshal(v)
	if e != nil {
		return e
	}
	data := c.Seal(nil, nil, b, []byte(v.Account))
	if e = os.WriteFile(v.path()+".new", data, 0600); e != nil {
		return e
	}
	return os.Rename(v.path()+".new", v.path())
}
func Restore(dir, id string) (*Vault, error) {
	encoded, e := keyring.Get(service, id)
	if errors.Is(e, keyring.ErrNotFound) {
		return nil, errors.New("找不到登录凭据，请重新登录")
	}
	if e != nil {
		return nil, errors.New("无法访问系统钥匙串，请解锁后重试")
	}
	v := &Vault{Root: dir, Account: id}
	v.key, e = base64.StdEncoding.DecodeString(encoded)
	if e != nil {
		return nil, e
	}
	c, e := v.codec()
	if e != nil {
		return nil, e
	}
	data, e := os.ReadFile(v.path())
	if e != nil {
		return nil, e
	}
	clear, e := c.Open(nil, nil, data, []byte(id))
	if e != nil {
		return nil, e
	}
	if e = json.Unmarshal(clear, v); e != nil || len(v.Data) == 0 {
		return nil, errors.New("登录会话不可用，请重新登录")
	}
	v.persisted.Store(true)
	return v, nil
}
func Forget(dir, id string) error {
	v := Vault{Root: dir, Account: id}
	_ = keyring.Delete(service, id)
	e := os.Remove(v.path())
	if errors.Is(e, os.ErrNotExist) {
		return nil
	}
	return e
}
