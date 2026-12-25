package api

import (
	"context"
	"database/sql"
	"errors"
	"net"
	"os"

	"connectrpc.com/connect"
	pb "github.com/roarc/orin/api/go/agent/v1"
	"github.com/roarc/orin/backend/internal/agent"
	"github.com/roarc/orin/backend/internal/users"
)

type AgentHandler struct {
	service *agent.Service
	users   *users.Service
}

func (h *AgentHandler) owner(ctx context.Context) (int64, error) {
	p, err := requirePrincipal(ctx)
	if err != nil {
		return 0, err
	}
	u, err := h.users.ProvisionUser(ctx, p)
	if err != nil {
		return 0, connect.NewError(connect.CodeInternal, errors.New("Could not load your account."))
	}
	return u.ID, nil
}

func agentResponse[T any](msg *T, err error) (*connect.Response[T], error) {
	switch {
	case err == nil:
		return connect.NewResponse(msg), nil
	case errors.Is(err, sql.ErrNoRows):
		return nil, connect.NewError(connect.CodeNotFound, errors.New("Job unavailable or already changed."))
	case errors.Is(err, agent.ErrQueue):
		return nil, connect.NewError(connect.CodeResourceExhausted, err)
	case errors.Is(err, agent.ErrTutor):
		return nil, connect.NewError(connect.CodeUnavailable, err)
	case errors.Is(err, agent.ErrVersion):
		return nil, connect.NewError(connect.CodeAborted, err)
	case errors.Is(err, agent.ErrStudied), errors.Is(err, agent.ErrDescription):
		return nil, connect.NewError(connect.CodeFailedPrecondition, err)
	case errors.Is(err, agent.ErrDuplicate), errors.Is(err, agent.ErrStale), errors.Is(err, agent.ErrInvalid), errors.Is(err, agent.ErrChanged), errors.Is(err, agent.ErrDraft):
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	default:
		return nil, connect.NewError(connect.CodeInternal, errors.New("Could not save or load this job. Please retry."))
	}
}

func (h *AgentHandler) canStart(ctx context.Context, addr string) bool {
	host, _, _ := net.SplitHostPort(addr)
	p, err := requirePrincipal(ctx)
	if err != nil || !net.ParseIP(host).IsLoopback() {
		return false
	}
	if p.Mode == "dev" {
		return true
	}
	operator := os.Getenv("ORIN_AI_OPERATOR_ID")
	if operator == "" {
		return false
	}
	u, err := h.users.ProvisionUser(ctx, p)
	return err == nil && u.PublicID == operator
}

func (h *AgentHandler) GetModel(ctx context.Context, req *connect.Request[pb.GetModelRequest]) (*connect.Response[pb.Model], error) {
	if _, err := requirePrincipal(ctx); err != nil {
		return nil, err
	}
	m := h.service.Model(ctx, false)
	m.CanStart = m.CanStart && h.canStart(ctx, req.Peer().Addr)
	return connect.NewResponse(m), nil
}

func (h *AgentHandler) StartModel(ctx context.Context, req *connect.Request[pb.StartModelRequest]) (*connect.Response[pb.Model], error) {
	if !h.canStart(ctx, req.Peer().Addr) {
		return nil, connect.NewError(connect.CodePermissionDenied, errors.New("Only the local operator can start the model."))
	}
	return connect.NewResponse(h.service.Model(ctx, true)), nil
}

func (h *AgentHandler) CreateJob(ctx context.Context, req *connect.Request[pb.CreateJobRequest]) (*connect.Response[pb.Job], error) {
	uid, err := h.owner(ctx)
	if err != nil {
		return nil, err
	}
	return agentResponse(h.service.Create(ctx, uid, req.Msg))
}

func (h *AgentHandler) ListJobs(ctx context.Context, req *connect.Request[pb.ListJobsRequest]) (*connect.Response[pb.ListJobsResponse], error) {
	uid, err := h.owner(ctx)
	if err != nil {
		return nil, err
	}
	return agentResponse(h.service.List(ctx, uid, req.Msg.Query))
}

func (h *AgentHandler) GetJob(ctx context.Context, req *connect.Request[pb.GetJobRequest]) (*connect.Response[pb.Job], error) {
	uid, err := h.owner(ctx)
	if err != nil {
		return nil, err
	}
	return agentResponse(h.service.Get(ctx, uid, req.Msg.Id))
}

func (h *AgentHandler) CancelJob(ctx context.Context, req *connect.Request[pb.CancelJobRequest]) (*connect.Response[pb.Job], error) {
	uid, err := h.owner(ctx)
	if err != nil {
		return nil, err
	}
	return agentResponse(h.service.Cancel(ctx, uid, req.Msg.Id))
}

func (h *AgentHandler) RetryJob(ctx context.Context, req *connect.Request[pb.RetryJobRequest]) (*connect.Response[pb.Job], error) {
	uid, err := h.owner(ctx)
	if err != nil {
		return nil, err
	}
	return agentResponse(h.service.Retry(ctx, uid, req.Msg.Id))
}

func (h *AgentHandler) DeleteJob(ctx context.Context, req *connect.Request[pb.DeleteJobRequest]) (*connect.Response[pb.DeleteJobResponse], error) {
	uid, err := h.owner(ctx)
	if err != nil {
		return nil, err
	}
	return agentResponse(&pb.DeleteJobResponse{}, h.service.Delete(ctx, uid, req.Msg.Id))
}

func (h *AgentHandler) ReviewJob(ctx context.Context, req *connect.Request[pb.ReviewJobRequest]) (*connect.Response[pb.Job], error) {
	uid, err := h.owner(ctx)
	if err != nil {
		return nil, err
	}
	return agentResponse(h.service.Review(ctx, uid, req.Msg))
}

func (h *AgentHandler) PublishJob(ctx context.Context, req *connect.Request[pb.PublishJobRequest]) (*connect.Response[pb.PublishJobResponse], error) {
	uid, err := h.owner(ctx)
	if err != nil {
		return nil, err
	}
	return agentResponse(h.service.Publish(ctx, uid, req.Msg))
}

func (h *AgentHandler) ListDocuments(ctx context.Context, _ *connect.Request[pb.ListDocumentsRequest]) (*connect.Response[pb.ListDocumentsResponse], error) {
	uid, err := h.owner(ctx)
	if err != nil {
		return nil, err
	}
	return agentResponse(h.service.Documents(ctx, uid))
}

func (h *AgentHandler) GetDocument(ctx context.Context, req *connect.Request[pb.GetDocumentRequest]) (*connect.Response[pb.Document], error) {
	uid, err := h.owner(ctx)
	if err != nil {
		return nil, err
	}
	return agentResponse(h.service.Document(ctx, uid, req.Msg.Id))
}

func (h *AgentHandler) DeleteDocument(ctx context.Context, req *connect.Request[pb.DeleteDocumentRequest]) (*connect.Response[pb.DeleteDocumentResponse], error) {
	uid, err := h.owner(ctx)
	if err != nil {
		return nil, err
	}
	return agentResponse(&pb.DeleteDocumentResponse{}, h.service.DeleteDocument(ctx, uid, req.Msg.Id))
}

func (h *AgentHandler) Tutor(ctx context.Context, req *connect.Request[pb.TutorRequest]) (*connect.Response[pb.TutorResponse], error) {
	uid, err := h.owner(ctx)
	if err != nil {
		return nil, err
	}
	return agentResponse(h.service.Tutor(ctx, uid, req.Msg))
}

func (h *AgentHandler) ApprovePlan(ctx context.Context, req *connect.Request[pb.ApprovePlanRequest]) (*connect.Response[pb.Job], error) {
	uid, err := h.owner(ctx)
	if err != nil {
		return nil, err
	}
	return agentResponse(h.service.ApprovePlan(ctx, uid, req.Msg))
}

func (h *AgentHandler) InspectCard(ctx context.Context, req *connect.Request[pb.InspectCardRequest]) (*connect.Response[pb.InspectCardResponse], error) {
	uid, err := h.owner(ctx)
	if err != nil {
		return nil, err
	}
	return agentResponse(h.service.InspectCard(ctx, uid, req.Msg))
}

func (h *AgentHandler) AskDocument(ctx context.Context, req *connect.Request[pb.AskDocumentRequest]) (*connect.Response[pb.AskDocumentResponse], error) {
	uid, err := h.owner(ctx)
	if err != nil {
		return nil, err
	}
	return agentResponse(h.service.AskDocument(ctx, uid, req.Msg))
}

func (h *AgentHandler) SuggestField(ctx context.Context, req *connect.Request[pb.SuggestFieldRequest]) (*connect.Response[pb.SuggestFieldResponse], error) {
	if _, err := h.owner(ctx); err != nil {
		return nil, err
	}
	return agentResponse(h.service.SuggestField(ctx, req.Msg))
}
