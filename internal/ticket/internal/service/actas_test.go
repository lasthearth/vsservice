package service

import (
	"context"
	"testing"

	ticketv1 "github.com/lasthearth/vsservice/gen/ticket/v1"
	"github.com/lasthearth/vsservice/internal/pkg/jwt"
	"github.com/lasthearth/vsservice/internal/server/interceptor"
	"google.golang.org/grpc/metadata"
)

// pulse is a service token with the act-as scope, optionally naming a moderator.
func pulse(acting ...string) context.Context {
	ctx := interceptor.ContextWithUserID(context.Background(), "pulse-m2m")
	ctx = interceptor.ContextWithClaims(ctx, &jwt.Claims{Scope: "tickets:manage tickets:act-as"})
	md := metadata.MD{}
	for _, id := range acting {
		md.Append(ActingStaffMetadataKey, id)
	}
	return metadata.NewIncomingContext(ctx, md)
}

func TestServiceTokenRepliesAsNamedModerator(t *testing.T) {
	s, _, _ := newTestService()
	tk := create(t, s, "p1")

	reply, err := s.AdminReplyTicket(pulse("mod-anna"), &ticketv1.AdminReplyTicketRequest{Id: tk.GetId(), Text: "Проверим"})
	if err != nil {
		t.Fatal(err)
	}
	last := reply.GetMessages()[len(reply.GetMessages())-1]
	if last.GetAuthorId() != "mod-anna" || reply.GetAssigneeId() != "mod-anna" {
		t.Fatalf("author %q assignee %q", last.GetAuthorId(), reply.GetAssigneeId())
	}
}

func TestServiceTokenMustNameOneModerator(t *testing.T) {
	s, _, _ := newTestService()
	tk := create(t, s, "p1")

	for name, ctx := range map[string]context.Context{
		"none":    pulse(),
		"two":     pulse("mod-anna", "mod-boris"),
		"spaces":  pulse("mod anna"),
		"toolong": pulse(string(make([]byte, maxActingStaffLen+1))),
	} {
		if _, err := s.AdminReplyTicket(ctx, &ticketv1.AdminReplyTicketRequest{Id: tk.GetId(), Text: "x"}); err == nil {
			t.Errorf("%s: reply without a valid moderator must fail", name)
		}
		if _, err := s.AdminGetTicket(ctx, &ticketv1.AdminGetTicketRequest{Id: tk.GetId()}); err == nil {
			t.Errorf("%s: read without a valid moderator must fail", name)
		}
	}
}

func TestPersonCannotActAsAnother(t *testing.T) {
	s, _, _ := newTestService()
	tk := create(t, s, "p1")

	ctx := interceptor.ContextWithClaims(as("admin"), &jwt.Claims{Scope: "tickets:manage"})
	ctx = metadata.NewIncomingContext(ctx, metadata.Pairs(ActingStaffMetadataKey, "mod-anna"))
	reply, err := s.AdminReplyTicket(ctx, &ticketv1.AdminReplyTicketRequest{Id: tk.GetId(), Text: "Проверим"})
	if err != nil {
		t.Fatal(err)
	}
	if reply.GetAssigneeId() != "admin" {
		t.Fatalf("header without act-as scope must be ignored, assignee %q", reply.GetAssigneeId())
	}
}
