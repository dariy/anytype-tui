package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"

	pb "github.com/dariy/anytype-tui/gen/pb"
	"github.com/dariy/anytype-tui/internal/anytype"
)

func main() {
	phrase := flag.String("phrase", "", "mnemonic seed phrase")
	logFile := flag.String("log", "/tmp/authtest.log", "file to write output to")
	flag.Parse()
	if *phrase == "" {
		fmt.Fprintln(os.Stderr, "usage: authtest --phrase '...'")
		os.Exit(1)
	}

	f, err := os.Create(*logFile)
	if err != nil {
		fmt.Fprintln(os.Stderr, "open log file:", err)
		os.Exit(1)
	}
	defer f.Close()
	out := io.MultiWriter(os.Stdout, f)

	log := func(format string, args ...any) {
		fmt.Fprintf(out, format+"\n", args...)
	}

	ctx := context.Background()

	log("=== discovering daemon ===")
	addr, err := anytype.EnsureRunning(ctx, "", "", nil)
	if err != nil {
		log("EnsureRunning: %v", err)
		os.Exit(1)
	}
	log("addr: %s", addr)

	log("\n=== connecting gRPC ===")
	client, err := anytype.New(addr)
	if err != nil {
		log("New: %v", err)
		os.Exit(1)
	}
	stub := client.Stub()

	log("\n=== WalletCreateSession ===")
	csResp, err := stub.WalletCreateSession(ctx, &pb.Rpc_Wallet_CreateSession_Request{
		Auth: &pb.Rpc_Wallet_CreateSession_Request_Mnemonic{Mnemonic: *phrase},
	})
	if err != nil {
		log("rpc error: %v", err)
		os.Exit(1)
	}
	log("  error code: %v", csResp.GetError().GetCode())
	log("  error desc: %q", csResp.GetError().GetDescription())
	log("  token:      %q", trunc(csResp.GetToken()))
	log("  appToken:   %q", trunc(csResp.GetAppToken()))
	log("  accountId:  %q", csResp.GetAccountId())
	if csResp.GetError().GetCode() != pb.Rpc_Wallet_CreateSession_Response_Error_NULL {
		os.Exit(1)
	}
	token := csResp.GetToken()
	if token == "" {
		log("empty token")
		os.Exit(1)
	}
	client.SetToken(token)

	log("\n=== AccountSelect (rootPath set) ===")
	rootPath := os.ExpandEnv("$HOME/.config/anytype/data")
	accountID := "AAnTm5W6cxg9M9butdVkt9VQQt4YjpzQhbox9oT82jAYwKHe"
	asResp, err := stub.AccountSelect(ctx, &pb.Rpc_Account_Select_Request{
		Id:       accountID,
		RootPath: rootPath,
	})
	if err != nil {
		log("rpc error: %v", err)
	} else {
		log("  error code: %v", asResp.GetError().GetCode())
		log("  error desc: %q", asResp.GetError().GetDescription())
		if acc := asResp.GetAccount(); acc != nil {
			log("  account id: %q", acc.GetId())
			if info := acc.GetInfo(); info != nil {
				log("  acctSpace:  %q", info.GetAccountSpaceId())
				log("  techSpace:  %q", info.GetTechSpaceId())
				log("  homeObj:    %q", info.GetHomeObjectId())
			}
		}
	}

	log("\n=== AccountSelect (empty rootPath) ===")
	asResp2, err := stub.AccountSelect(ctx, &pb.Rpc_Account_Select_Request{
		Id: accountID,
	})
	if err != nil {
		log("rpc error: %v", err)
	} else {
		log("  error code: %v", asResp2.GetError().GetCode())
		log("  error desc: %q", asResp2.GetError().GetDescription())
	}

	log("\n=== WorkspaceGetAll ===")
	waResp, err := stub.WorkspaceGetAll(ctx, &pb.Rpc_Workspace_GetAll_Request{})
	if err != nil {
		log("rpc error: %v", err)
	} else {
		log("  error code:    %v", waResp.GetError().GetCode())
		log("  error desc:    %q", waResp.GetError().GetDescription())
		log("  workspace ids: %v", waResp.GetWorkspaceIds())
	}

	log("\n=== GetSpaces via ObjectSearch in techSpace ===")
	techSpaceID := ""
	if acc := asResp.GetAccount(); acc != nil {
		if info := acc.GetInfo(); info != nil {
			techSpaceID = info.GetTechSpaceId()
		}
	}
	log("  techSpaceID: %q", techSpaceID)
	client.TechSpaceID = techSpaceID
	spaces, err := client.GetSpaces(ctx, "")
	if err != nil {
		log("  GetSpaces error: %v", err)
	} else {
		log("  spaces (%d):", len(spaces))
		for _, s := range spaces {
			log("    %s  %q", s.ID, s.Name)
		}
	}

	log("\ndone — log saved to %s", *logFile)
}

func trunc(s string) string {
	if len(s) > 20 {
		return s[:20] + "…"
	}
	return s
}
