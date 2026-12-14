package handler

import (
	"bytes"
	"errors"
	"fmt"
	"html/template"
	"io/fs"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Sc4rlxrd/Trip-Weather-Go/internal/auth"
	"github.com/Sc4rlxrd/Trip-Weather-Go/internal/middleware"
	"github.com/Sc4rlxrd/Trip-Weather-Go/internal/model"
	"github.com/Sc4rlxrd/Trip-Weather-Go/internal/service"
	"github.com/Sc4rlxrd/Trip-Weather-Go/web"
)

const genericError = "Erro interno. Tente novamente em instantes."

type PageOptions struct {
	CookieSecure bool          // true quando servido por HTTPS
	CookieTTL    time.Duration // validade do cookie, alinhada ao JWT_TTL
}

type PageHandler struct {
	authSvc *service.AuthService
	tripSvc *service.TripService
	opts    PageOptions
	tmpl    map[string]*template.Template
	static  fs.FS
	files   http.Handler
}

func NewPageHandler(authSvc *service.AuthService, tripSvc *service.TripService, opts PageOptions) (*PageHandler, error) {
	tmpl := make(map[string]*template.Template, 2)
	for _, page := range []string{"auth", "trips"} {
		t, err := template.ParseFS(web.FS, "templates/layout.html", "templates/"+page+".html")
		if err != nil {
			return nil, fmt.Errorf("parse template %q: %w", page, err)
		}
		tmpl[page] = t
	}
	static, err := fs.Sub(web.FS, "static")
	if err != nil {
		return nil, err
	}
	return &PageHandler{
		authSvc: authSvc, tripSvc: tripSvc, opts: opts,
		tmpl: tmpl, static: static, files: http.FileServerFS(static),
	}, nil
}

// render monta a página inteira em memória antes de responder, para um erro de template
// nunca deixar HTML pela metade.
func (h *PageHandler) render(c *gin.Context, status int, page string, data pageData) {
	var buf bytes.Buffer
	if err := h.tmpl[page].ExecuteTemplate(&buf, "layout", data); err != nil {
		internalError(c, err)
		return
	}
	c.Header("Cache-Control", "no-store") // o botão Voltar não deve mostrar dados após o logout
	c.Data(status, "text/html; charset=utf-8", buf.Bytes())
}

func (h *PageHandler) Static(c *gin.Context) {
	name := strings.TrimPrefix(c.Param("filepath"), "/")
	info, err := fs.Stat(h.static, name)
	if err != nil || info.IsDir() { // sem listagem de diretório
		c.Status(http.StatusNotFound)
		return
	}
	c.Header("Cache-Control", "public, max-age=3600")
	c.Request.URL.Path = "/" + name
	h.files.ServeHTTP(c.Writer, c.Request)
}

// ---- autenticação ----

func (h *PageHandler) LoginPage(c *gin.Context) {
	h.render(c, http.StatusOK, "auth", pageData{Title: "Entrar"})
}

func (h *PageHandler) Login(c *gin.Context) {
	email, password := c.PostForm("email"), c.PostForm("password")

	token, err := h.authSvc.Login(c.Request.Context(), email, password)
	switch {
	case err == nil:
		h.setSession(c, token, int(h.opts.CookieTTL.Seconds()))
		c.Redirect(http.StatusSeeOther, "/")
	case errors.Is(err, service.ErrInvalidCredentials):
		h.authFail(c, http.StatusUnauthorized, "E-mail ou senha inválidos.", email)
	default:
		slog.Error("login failed", "err", err)
		h.authFail(c, http.StatusInternalServerError, genericError, email)
	}
}

func (h *PageHandler) Register(c *gin.Context) {
	email, password := c.PostForm("email"), c.PostForm("password")
	ctx := c.Request.Context()

	if _, err := h.authSvc.Register(ctx, email, password); err != nil {
		status, msg := registerError(err)
		h.authFail(c, status, msg, email)
		return
	}
	token, err := h.authSvc.Login(ctx, email, password) // já entra logado depois de criar a conta
	if err != nil {
		slog.Error("login after register failed", "err", err)
		h.authFail(c, http.StatusInternalServerError, genericError, email)
		return
	}
	h.setSession(c, token, int(h.opts.CookieTTL.Seconds()))
	c.Redirect(http.StatusSeeOther, "/")
}

func (h *PageHandler) Logout(c *gin.Context) {
	h.setSession(c, "", -1)
	c.Redirect(http.StatusSeeOther, "/login")
}

func (h *PageHandler) authFail(c *gin.Context, status int, msg, email string) {
	h.render(c, status, "auth", pageData{Title: "Entrar", Error: msg, Email: email})
}

func (h *PageHandler) setSession(c *gin.Context, token string, maxAge int) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     auth.SessionCookieName,
		Value:    token,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true, // inacessível a JavaScript
		Secure:   h.opts.CookieSecure,
		SameSite: http.SameSiteLaxMode, // não vai em POST vindo de outro site
	})
}

func registerError(err error) (int, string) {
	switch {
	case errors.Is(err, service.ErrInvalidEmail):
		return http.StatusBadRequest, "E-mail inválido."
	case errors.Is(err, service.ErrWeakPassword):
		return http.StatusBadRequest, "A senha deve ter entre 8 e 72 caracteres."
	case errors.Is(err, service.ErrEmailTaken):
		return http.StatusConflict, "Este e-mail já está cadastrado."
	default:
		slog.Error("register failed", "err", err)
		return http.StatusInternalServerError, genericError
	}
}

// ---- viagens ----

func (h *PageHandler) Home(c *gin.Context) {
	h.renderTrips(c, http.StatusOK, "", tripForm{})
}

func (h *PageHandler) CreateTrip(c *gin.Context) {
	id, _ := middleware.IdentityFrom(c)
	form := tripForm{
		Destination:   c.PostForm("destination"),
		StartDate:     c.PostForm("startDate"),
		EndDate:       c.PostForm("endDate"),
		DepartureTime: c.PostForm("departureTime"),
	}

	start, err1 := time.Parse(time.DateOnly, form.StartDate)
	end, err2 := time.Parse(time.DateOnly, form.EndDate)
	if err1 != nil || err2 != nil {
		h.renderTrips(c, http.StatusBadRequest, "Informe as datas de ida e volta.", form)
		return
	}

	_, err := h.tripSvc.Create(c.Request.Context(), id.UserID, service.CreateTripInput{
		Destination: form.Destination, StartDate: start, EndDate: end, DepartureTime: form.DepartureTime,
	})
	if err != nil {
		status, msg := tripFormError(err)
		h.renderTrips(c, status, msg, form) // mantém o que a pessoa digitou
		return
	}
	c.Redirect(http.StatusSeeOther, "/") // Post/Redirect/Get: F5 não reenvia o formulário
}

func (h *PageHandler) DeleteTrip(c *gin.Context) {
	id, _ := middleware.IdentityFrom(c)
	if tripID, err := strconv.ParseInt(c.Param("id"), 10, 64); err == nil && tripID > 0 {
		switch err := h.tripSvc.Delete(c.Request.Context(), id.UserID, tripID); {
		case err == nil, errors.Is(err, service.ErrTripNotFound): // idempotente
		default:
			slog.Error("delete trip failed", "err", err)
			h.renderTrips(c, http.StatusInternalServerError, "Não foi possível excluir a viagem.", tripForm{})
			return
		}
	}
	c.Redirect(http.StatusSeeOther, "/")
}

func (h *PageHandler) renderTrips(c *gin.Context, status int, msg string, form tripForm) {
	id, _ := middleware.IdentityFrom(c)
	trips, err := h.tripSvc.List(c.Request.Context(), id.UserID)
	if err != nil {
		internalError(c, err)
		return
	}
	views := make([]tripView, 0, len(trips))
	for _, t := range trips {
		views = append(views, toTripView(t))
	}
	h.render(c, status, "trips", pageData{
		Title: "Minhas viagens", LoggedIn: true, Error: msg,
		Trips: views, Form: form, Today: time.Now().UTC().Format(time.DateOnly),
	})
}

func tripFormError(err error) (int, string) {
	switch {
	case errors.Is(err, service.ErrInvalidDestination):
		return http.StatusBadRequest, "Informe um destino (até 100 caracteres)."
	case errors.Is(err, service.ErrInvalidDates):
		return http.StatusBadRequest, "Datas inválidas: a ida não pode ser no passado, a volta não pode ser antes da ida e a viagem pode ter no máximo 30 dias."
	case errors.Is(err, service.ErrInvalidDeparture):
		return http.StatusBadRequest, "Horário de saída inválido."
	case errors.Is(err, service.ErrTripLimitReached):
		return http.StatusConflict, "Você atingiu o limite de viagens. Exclua alguma para cadastrar outra."
	case errors.Is(err, model.ErrLocationNotFound):
		return http.StatusUnprocessableEntity, "Não encontramos esse destino. Tente o nome de uma cidade."
	case errors.Is(err, service.ErrUpstream):
		return http.StatusBadGateway, "O serviço de previsão está indisponível. Tente novamente em instantes."
	default:
		slog.Error("create trip failed", "err", err)
		return http.StatusInternalServerError, genericError
	}
}
