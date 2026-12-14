package service

import (
	"fmt"
	"strings"

	"github.com/Sc4rlxrd/Trip-Weather-Go/internal/model"
)

func statusLabel(s model.ForecastStatus) string {
	switch s {
	case model.ForecastAvailable:
		return "Disponível ✅"
	case model.ForecastPartial:
		return "Parcial ⚠️"
	default:
		return "Indisponível ⏳"
	}
}

func tripHeader(t model.Trip) string {
	return fmt.Sprintf("📍 Destino: %s\n🏙️ %s - %s - %s\n🗓️ %s → %s\n🕖 Saída: %s",
		t.Destination, t.City, t.State, t.Country,
		t.StartDate.Format("02/01/2006"), t.EndDate.Format("02/01/2006"), t.DepartureTime)
}

func newTripMessage(t model.Trip) string {
	return fmt.Sprintf("🌤️ Trip Weather\n\n📌 Nova viagem monitorada (usuário #%d)\n\n%s\n\nPrevisão: %s",
		t.UserID, tripHeader(t), statusLabel(t.Status))
}

func forecastChangedMessage(t model.Trip, status model.ForecastStatus, fresh []model.DailyForecast) string {
	var b strings.Builder
	fmt.Fprintf(&b, "🌤️ Trip Weather\n\n🔄 Previsão atualizada\n\n%s\n\nPrevisão: %s\n", tripHeader(t), statusLabel(status))
	for _, f := range fresh {
		fmt.Fprintf(&b, "\n• %s: %.0f–%.0f °C, chuva %d%%", f.Date.Format("02/01"), f.TempMin, f.TempMax, f.PrecipProbMax)
	}
	return b.String()
}
