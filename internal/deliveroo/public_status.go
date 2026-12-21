package deliveroo

import (
	"context"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/steipete/ordercli/internal/browserpage"
)

var (
	quantityOnlyRe      = regexp.MustCompile(`^\d+\s*x$`)
	readBrowserPageText = browserpage.ReadText
)

type PublicStatus struct {
	URL              string   `json:"url,omitempty"`
	Title            string   `json:"title,omitempty"`
	Customer         string   `json:"customer,omitempty"`
	EstimatedArrival string   `json:"estimated_arrival,omitempty"`
	Status           string   `json:"status,omitempty"`
	StatusDetail     string   `json:"status_detail,omitempty"`
	Courier          string   `json:"courier,omitempty"`
	Transport        string   `json:"transport,omitempty"`
	Address          string   `json:"address,omitempty"`
	Restaurant       string   `json:"restaurant,omitempty"`
	OrderNumber      string   `json:"order_number,omitempty"`
	Items            []string `json:"items,omitempty"`
	RawText          string   `json:"raw_text,omitempty"`
}

func FetchPublicStatus(ctx context.Context, targetURL string, timeout time.Duration) (PublicStatus, error) {
	res, err := readBrowserPageText(ctx, targetURL, browserpage.Options{
		Timeout:  timeout,
		Headless: true,
	})
	if err != nil {
		return PublicStatus{}, err
	}
	status := ParsePublicStatus(res.Text)
	status.URL = res.FinalURL
	status.Title = res.Title
	status.RawText = res.Text
	return status, nil
}

func ParsePublicStatus(text string) PublicStatus {
	lines := compactLines(text)
	out := PublicStatus{}
	const customerPrefix = "This order is for "
	customer := slices.IndexFunc(lines, func(line string) bool { return strings.HasPrefix(line, customerPrefix) })
	delivery := slices.Index(lines, "Delivery")
	details := slices.Index(lines, "Order Details")
	arrival := slices.Index(lines, "Estimated arrival")

	// Page sections can move independently. Only a later heading ends a section.
	sectionAfter := func(start int) []string {
		if start < 0 {
			return nil
		}
		end := len(lines)
		for _, next := range []int{customer, delivery, details, arrival} {
			if next > start && next < end {
				end = next
			}
		}
		return lines[start+1 : end]
	}

	if customer >= 0 {
		out.Customer = strings.TrimSpace(strings.TrimPrefix(lines[customer], customerPrefix))
	}
	status := sectionAfter(customer)
	if eta := sectionAfter(arrival); len(eta) > 0 {
		out.EstimatedArrival = eta[0]
		if len(eta) > 1 {
			status = eta[1:]
		}
	}
	if len(status) > 0 && !isNoiseMarker(status[0]) {
		out.Status = status[0]
		if len(status) > 1 && !isNoiseMarker(status[1]) {
			out.StatusDetail = status[1]
		}
	}

	if section := sectionAfter(delivery); len(section) > 0 {
		switch len(section) {
		case 1:
			out.Address = section[0]
		case 2:
			out.Courier = section[0]
			if looksLikeAddress(section[1]) {
				out.Address = section[1]
			} else {
				out.Transport = section[1]
			}
		default:
			out.Courier = section[0]
			out.Transport = section[1]
			out.Address = section[2]
		}
	}

	if lines := sectionAfter(details); len(lines) > 0 {
		out.Restaurant = lines[0]
		if len(lines) > 1 {
			out.OrderNumber = lines[1]
		}
		for i := 2; i < len(lines); i++ {
			line := lines[i]
			if isFooterMarker(line) {
				break
			}
			if quantityOnlyRe.MatchString(line) {
				if i+1 < len(lines) && !isFooterMarker(lines[i+1]) {
					out.Items = append(out.Items, line+" "+lines[i+1])
					i++
				}
				continue
			}
			if strings.Contains(line, "x ") || strings.Contains(line, "x\t") {
				out.Items = append(out.Items, line)
			}
		}
	}

	return out
}

func compactLines(text string) []string {
	raw := strings.Split(text, "\n")
	lines := make([]string, 0, len(raw))
	for _, line := range raw {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		lines = append(lines, line)
	}
	return lines
}

func looksLikeAddress(line string) bool {
	line = strings.TrimSpace(line)
	return strings.Contains(line, ",") || strings.ContainsAny(line, "0123456789")
}

func isFooterMarker(line string) bool {
	switch line {
	case "Discover Deliveroo", "Investors", "About us", "Takeaway", "More", "Legal", "Support", "Cookies", "© 2026 Deliveroo":
		return true
	default:
		return false
	}
}

func isNoiseMarker(line string) bool {
	switch line {
	case "Keyboard shortcuts", "Terms", "Report a map error", "Delivery", "Order Details":
		return true
	default:
		return isFooterMarker(line)
	}
}
