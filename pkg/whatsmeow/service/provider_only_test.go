package whatsmeow_service

import (
    "context"
    "testing"
    "time"

    "github.com/evolution-foundation/evolution-go/pkg/syncmap"
    "go.mau.fi/whatsmeow"
    "go.mau.fi/whatsmeow/store"
    "go.mau.fi/whatsmeow/types"
)

func clientsWith(instanceId string, client *whatsmeow.Client) *syncmap.Map[*whatsmeow.Client] {
    clients := syncmap.New[*whatsmeow.Client]()
    clients.Set(instanceId, client)
    return clients
}

func TestExpiredDisconnectedQROwnerCanStillClearItsCode(t *testing.T) {
    client := &whatsmeow.Client{}
    owner := &MyClient{userID: "attempt", WAClient: client, clientPointer: clientsWith("attempt", client)}
    if client.IsConnected() {
        t.Fatal("test client unexpectedly connected")
    }
    if !owner.ownsQRSession() {
        t.Fatal("disconnected owner cannot clean up its expired QR")
    }
    owner.clientPointer.Delete("attempt")
    if !owner.ownsQRSession() {
        t.Fatal("removed owner cannot clear its remaining QR")
    }
}

func TestOldQROwnerCannotStopANewAttempt(t *testing.T) {
    oldClient := &whatsmeow.Client{}
    newClient := &whatsmeow.Client{}
    owner := &MyClient{userID: "attempt", WAClient: oldClient, clientPointer: clientsWith("attempt", newClient)}
    if owner.ownsQRSession() {
        t.Fatal("old QR owner could clear or stop the replacement attempt")
    }
}

// The provider deliberately drops contact/chat data and message plaintext, while
// leaving the cryptographic stores supplied by the SQL container intact.
func TestProviderOnlyStoresDropUserData(t *testing.T) {
    ctx := context.Background()
    device := &store.Device{}
    configureProviderStores(device)
    jid := types.NewJID("5511999999999", types.DefaultUserServer)
    if err := device.Contacts.PutContactName(ctx, jid, "Maria", "Maria Silva"); err != nil {
        t.Fatal(err)
    }
    contacts, err := device.Contacts.GetAllContacts(ctx)
    if err != nil || len(contacts) != 0 {
        t.Fatalf("contact data persisted: %v, %v", contacts, err)
    }
    if err := device.ChatSettings.PutArchived(ctx, jid, true); err != nil {
        t.Fatal(err)
    }
    settings, err := device.ChatSettings.GetChatSettings(ctx, jid)
    if err != nil || settings.Archived {
        t.Fatalf("chat data persisted: %v, %v", settings, err)
    }
    hash := [32]byte{1}
    if err := device.EventBuffer.PutBufferedEvent(ctx, hash, []byte("private message"), time.Now()); err != nil {
        t.Fatal(err)
    }
    event, err := device.EventBuffer.GetBufferedEvent(ctx, hash)
    if err != nil || event != nil {
        t.Fatalf("message plaintext persisted: %v, %v", event, err)
    }
}

// Simulates sqlstore.Container.PutDevice installing SQL-backed stores on first pairing.
type pairingContactStore struct {
    store.NoopStore
    writes int
}

func (s *pairingContactStore) PutContactName(ctx context.Context, jid types.JID, fullName, firstName string) error {
    s.writes++
    return nil
}

type initializingContainer struct {
    store.NoopStore
    sqlStore pairingContactStore
}

func (c *initializingContainer) PutDevice(ctx context.Context, device *store.Device) error {
    device.SetAllStores(&c.sqlStore)
    device.Container = c
    device.Initialized = true
    return nil
}

func TestFirstPairingAndSubsequentSavesDoNotRestoreContactPersistence(t *testing.T) {
    ctx := context.Background()
    container := &initializingContainer{}
    device := &store.Device{Container: container}
    configureProviderStores(device)
    jid := types.NewJID("5511999999999", types.DefaultUserServer)
    for i := 0; i < 2; i++ {
        if err := device.Save(ctx); err != nil {
            t.Fatal(err)
        }
        if err := device.Contacts.PutContactName(ctx, jid, "Maria", "Maria Silva"); err != nil {
            t.Fatal(err)
        }
        if container.sqlStore.writes != 0 {
            t.Fatal("pairing restored SQL contact persistence")
        }
        if device.Sessions != &container.sqlStore {
            t.Fatal("protocol session storage was replaced")
        }
    }
}
