package anytype

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	pb "github.com/dariy/anytype-tui/gen/pb"
	model "github.com/dariy/anytype-tui/gen/pkg/lib/pb/model"
	"github.com/dariy/anytype-tui/internal/config"
)

// RecoverWithMnemonic authenticates against an already-running Anytype daemon.
// WalletCreateSession gives a full-scope session token, then AccountSelect
// initialises the session against the account found in the local data directory.
func (c *Client) RecoverWithMnemonic(ctx context.Context, mnemonic string) error {
	csResp, err := c.stub.WalletCreateSession(ctx, &pb.Rpc_Wallet_CreateSession_Request{
		Auth: &pb.Rpc_Wallet_CreateSession_Request_Mnemonic{Mnemonic: mnemonic},
	})
	if err != nil {
		return fmt.Errorf("WalletCreateSession: %w", err)
	}
	if csResp.GetError().GetCode() != pb.Rpc_Wallet_CreateSession_Response_Error_NULL {
		return fmt.Errorf("WalletCreateSession: %s", csResp.GetError().GetDescription())
	}
	token := csResp.GetToken()
	if token == "" {
		return fmt.Errorf("WalletCreateSession returned empty token")
	}
	c.SetToken(token)

	rootPath, accountID, err := discoverAccount()
	if err != nil {
		return fmt.Errorf("discovering account: %w", err)
	}

	asResp, err := c.stub.AccountSelect(ctx, &pb.Rpc_Account_Select_Request{
		Id:       accountID,
		RootPath: rootPath,
	})
	if err != nil {
		return fmt.Errorf("AccountSelect: %w", err)
	}
	if asResp.GetError().GetCode() != pb.Rpc_Account_Select_Response_Error_NULL {
		return fmt.Errorf("AccountSelect: %s", asResp.GetError().GetDescription())
	}
	if info := asResp.GetAccount().GetInfo(); info != nil {
		c.TechSpaceID = info.GetTechSpaceId()
	}

	if appToken := csResp.GetAppToken(); appToken != "" {
		cfg, err := config.Load()
		if err != nil {
			return fmt.Errorf("loading config: %w", err)
		}
		cfg.AppKey = appToken
		cfg.LastAccountID = accountID
		if err := config.Save(cfg); err != nil {
			return fmt.Errorf("saving config: %w", err)
		}
	}

	return nil
}

// discoverAccount locates the Anytype data directory and account ID by scanning
// known paths. Returns (rootPath, accountID, error).
func discoverAccount() (string, string, error) {
	home, _ := os.UserHomeDir()
	candidates := []string{
		filepath.Join(home, ".config", "anytype", "data"),
		filepath.Join(home, ".local", "share", "anytype"),
	}
	for _, root := range candidates {
		entries, err := os.ReadDir(root)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if !e.IsDir() {
				continue
			}
			name := e.Name()
			// Account IDs are long alphanumeric strings; skip short or known non-account dirs.
			if len(name) < 32 || strings.ContainsAny(name, " ./\\") {
				continue
			}
			return root, name, nil
		}
	}
	return "", "", fmt.Errorf("no account directory found in %v", candidates)
}

// ReconnectWithAppKey authenticates via the persistent app key (Path B):
// WalletCreateSession → SetToken → AccountSelect (to populate TechSpaceID).
func (c *Client) ReconnectWithAppKey(ctx context.Context, appKey string) error {
	csResp, err := c.stub.WalletCreateSession(ctx, &pb.Rpc_Wallet_CreateSession_Request{
		Auth: &pb.Rpc_Wallet_CreateSession_Request_AppKey{AppKey: appKey},
	})
	if err != nil {
		return fmt.Errorf("WalletCreateSession: %w", err)
	}
	if csResp.GetError().GetCode() != pb.Rpc_Wallet_CreateSession_Response_Error_NULL {
		return fmt.Errorf("WalletCreateSession: %s", csResp.GetError().GetDescription())
	}
	token := csResp.GetToken()
	if token == "" {
		token = csResp.GetAppToken()
	}
	if token == "" {
		return fmt.Errorf("WalletCreateSession returned empty token")
	}
	c.SetToken(token)

	cfg, _ := config.Load()
	if cfg.LastAccountID != "" {
		rootPath, _, _ := discoverAccount()
		asResp, err := c.stub.AccountSelect(ctx, &pb.Rpc_Account_Select_Request{
			Id:       cfg.LastAccountID,
			RootPath: rootPath,
		})
		if err == nil && asResp.GetError().GetCode() == pb.Rpc_Account_Select_Response_Error_NULL {
			if info := asResp.GetAccount().GetInfo(); info != nil {
				c.TechSpaceID = info.GetTechSpaceId()
			}
		}
	}
	return nil
}

// StartLocalLinkChallenge requests a new LocalLink challenge from a running Anytype desktop app.
// Returns the challengeId to pass to SolveLocalLinkChallenge.
func (c *Client) StartLocalLinkChallenge(ctx context.Context) (string, error) {
	resp, err := c.stub.AccountLocalLinkNewChallenge(ctx, &pb.Rpc_Account_LocalLink_NewChallenge_Request{
		AppName: "anytype-tui",
		Scope:   model.Account_Auth_Limited,
	})
	if err != nil {
		return "", fmt.Errorf("AccountLocalLinkNewChallenge: %w", err)
	}
	if resp.GetError().GetCode() != pb.Rpc_Account_LocalLink_NewChallenge_Response_Error_NULL {
		return "", fmt.Errorf("AccountLocalLinkNewChallenge: %s", resp.GetError().GetDescription())
	}
	challengeID := resp.GetChallengeId()
	if challengeID == "" {
		return "", fmt.Errorf("AccountLocalLinkNewChallenge returned empty challengeId")
	}
	return challengeID, nil
}

// SolveLocalLinkChallenge submits the 4-digit code shown in the Anytype desktop popup.
// On success the session token is set on the client and appKey is persisted to config for future Path B reconnects.
func (c *Client) SolveLocalLinkChallenge(ctx context.Context, challengeID, answer string) error {
	resp, err := c.stub.AccountLocalLinkSolveChallenge(ctx, &pb.Rpc_Account_LocalLink_SolveChallenge_Request{
		ChallengeId: challengeID,
		Answer:      answer,
	})
	if err != nil {
		return fmt.Errorf("AccountLocalLinkSolveChallenge: %w", err)
	}
	if resp.GetError().GetCode() != pb.Rpc_Account_LocalLink_SolveChallenge_Response_Error_NULL {
		return fmt.Errorf("AccountLocalLinkSolveChallenge: %s", resp.GetError().GetDescription())
	}

	sessionToken := resp.GetSessionToken()
	if sessionToken == "" {
		return fmt.Errorf("AccountLocalLinkSolveChallenge returned empty sessionToken")
	}

	if appKey := resp.GetAppKey(); appKey != "" {
		cfg, err := config.Load()
		if err != nil {
			return fmt.Errorf("loading config: %w", err)
		}
		cfg.AppKey = appKey
		if err := config.Save(cfg); err != nil {
			return fmt.Errorf("saving config: %w", err)
		}
	}

	c.SetToken(sessionToken)
	return nil
}
