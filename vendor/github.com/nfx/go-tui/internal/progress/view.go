// Copyright 2026 Serge Smertin
// SPDX-License-Identifier: MIT

package progress

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"iter"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/nfx/go-tui/internal/ansi"
	"github.com/nfx/go-tui/internal/render"
	"github.com/nfx/go-tui/internal/term"
	"github.com/nfx/go-tui/theme"
)

// progressView is the data of every progress slot but Hint, from one
// snapshot of the state. Rate, Remaining and Elapsed are empty when dropped
// to fit the row; Remaining also while unknown, which is distinct from "0s".
type progressView struct {
	// Label is the caller label on one line; in Frame, the Label slot.
	Label string
	// Metrics is the Metrics slot, in the Frame of [theme.Progress.Compact]
	// bars only.
	Metrics string
	// Bar is the bar, sized to the row, in Frame only.
	Bar     string
	Current int64
	// Total is the size of the work; not positive when unknown.
	Total int64
	// Percent is the completion, 0 to 100; 0 without a positive Total.
	Percent int
	// Amount is the bytes read of a file and, with a positive Total, its
	// size, in binary units: "3.0 MiB / 10.0 MiB". Empty for counted bars.
	Amount string
	// Rate is formatted by [WithFormatRate], without the "/s" unit; for a
	// file, in binary units without it.
	Rate      string
	Remaining string
	Elapsed   string
	// when [WithProgressItemLabel] is enabled.
	ItemLabel string
	// Values are the shown metrics with their units, in the order they are
	// kept: amount, rate, remaining and elapsed time.
	Values []string
	// Hints are the shown metrics as pairs of a value and its unit, in the
	// same order, led by the count of a counted bar with a total. The Hint
	// slot renders them.
	Hints render.HintView
}

// progressMetric is one metric of a snapshot: its value for the legacy
// field of its kind, the value with its units for Values, and its pair for
// Hints. A metric with only a pair, such as the count of a counted bar, has
// no kind.
type progressMetric struct {
	kind  progressMetricKind
	value string
	shown string
	pair  render.Hint
}

type progressMetrics []progressMetric

// candidates yields the number of metrics to render, dropping the
// last metric first and shortening item labels in ms before dropping them.
func (ms progressMetrics) candidates(width int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for n := len(ms); n >= 0; n-- {
			if !yield(n) {
				return
			}
			if n == 0 || ms[n-1].kind != itemLabelMetric {
				continue
			}
			m := &ms[n-1]
			label := m.pair.Left
			for keep := min(label.Width()-1, width); keep >= 2; keep-- {
				m.pair.Left = label.TruncateColumns(keep)
				m.value = m.pair.Left.String()
				m.shown = m.value
				if !yield(n) {
					return
				}
			}
		}
	}
}

// progressMetricKind names the legacy field of a metric.
type progressMetricKind int

const (
	pairOnly progressMetricKind = iota
	amountMetric
	rateMetric
	remainingMetric
	elapsedMetric
	itemLabelMetric
)

// metrics returns every available metric of the current state, in the
// order they are kept: amount, rate, remaining and elapsed time.
func (p *Progressbar) metrics(rate float64) progressMetrics {
	var ms progressMetrics
	switch {
	case p.bytes:
		amount := p.byteSize(float64(p.currentNum))
		if p.maxNum > 0 {
			amount += " / " + p.byteSize(float64(p.maxNum))
		}
		ms = append(ms, progressMetric{kind: amountMetric, value: amount, shown: amount, pair: p.amountPair()})
	case p.maxNum > 0:
		count := render.Hint{Left: ansi.Text(fmt.Sprintf("%d / %d", p.currentNum, p.maxNum)), Right: ansi.Text("items")}
		ms = append(ms, progressMetric{pair: count})
	}
	if p.showRate {
		ms = append(ms, p.rateMetric(rate))
	}
	if p.showEstimate && rate > 0 && p.maxNum > 0 {
		d := p.remainingSeconds(rate).String()
		ms = append(ms, progressMetric{
			kind: remainingMetric, value: d, shown: d + " remaining",
			pair: render.Hint{Left: ansi.Text(d), Right: ansi.Text("left")},
		})
	}
	if p.showElapsed {
		d := p.elapsed.Truncate(time.Second).String()
		ms = append(ms, progressMetric{
			kind: elapsedMetric, value: d, shown: d + " elapsed",
			pair: render.Hint{Left: ansi.Text(d), Right: ansi.Text("elapsed")},
		})
	}
	if p.itemLabels != nil {
		label := p.activeLabel()
		if label != "" {
			ms = append(ms, progressMetric{
				kind: itemLabelMetric, value: label, shown: label,
				pair: render.Hint{Left: ansi.Text(label)},
			})
		}
	}
	return ms
}

// amountPair is the bytes read and the size of a file. Amounts in one unit
// share it; otherwise each keeps its own, and the pair has no right side.
func (p *Progressbar) amountPair() render.Hint {
	read, unit := p.byteParts(float64(p.currentNum))
	if p.maxNum <= 0 {
		return render.Hint{Left: ansi.Text(read), Right: ansi.Text(unit)}
	}
	size, sizeUnit := p.byteParts(float64(p.maxNum))
	if unit != sizeUnit {
		return render.Hint{Left: ansi.Text(read + " " + unit + " / " + size + " " + sizeUnit)}
	}
	return render.Hint{Left: ansi.Text(read + " / " + size), Right: ansi.Text(unit)}
}

// rateMetric is the rate of the bar: bytes per second for a file, unless
// [WithFormatRate] formats it, which then owns the unit before "/s".
func (p *Progressbar) rateMetric(rate float64) progressMetric {
	if p.bytes && p.fmtRate == nil {
		value, unit := p.byteParts(rate)
		shown := value + " " + unit
		return progressMetric{
			kind: rateMetric, value: shown, shown: shown + "/s",
			pair: render.Hint{Left: ansi.Text(value), Right: ansi.Text(unit + "/s")},
		}
	}
	value := ansi.Text(p.formatRate(rate)).OneLine()
	right := "/s"
	if p.fmtRate == nil {
		right = "items/s"
	}
	return progressMetric{
		kind: rateMetric, value: value, shown: value + "/s",
		pair: render.Hint{Left: ansi.Text(value), Right: ansi.Text(right)},
	}
}

// view returns the progress data with the metrics ms shown.
func (p *Progressbar) view(ms progressMetrics) progressView {
	v := progressView{
		Label:   p.label.OneLine(),
		Current: p.currentNum,
		Total:   p.maxNum,
		Percent: min(100, max(0, int(p.completion()*100))),
	}
	for _, m := range ms {
		v.Hints = append(v.Hints, m.pair)
		var field *string
		switch m.kind {
		case amountMetric:
			field = &v.Amount
		case rateMetric:
			field = &v.Rate
		case remainingMetric:
			field = &v.Remaining
		case elapsedMetric:
			field = &v.Elapsed
		case itemLabelMetric:
			field = &v.ItemLabel
		default:
			continue
		}
		*field = m.value
		v.Values = append(v.Values, m.shown)
	}
	return v
}

// rows renders the bar in width columns and at most height rows from one
// snapshot of the state, in the layout of the theme. A height below two
// rows takes the compact row; a height that is not positive is unknown.
func (p *Progressbar) rows(width, height int, now time.Time) ([]ansi.Text, error) {
	p.increment(now)
	if width <= 0 {
		return []ansi.Text{nil}, nil
	}
	ms := p.metrics(p.rollingRate())
	if !p.look.style.Compact && (height <= 0 || height >= 2) {
		return p.stacked(width, ms)
	}
	row, err := p.compact(width, ms)
	return []ansi.Text{row}, err
}

// compact renders the single row of the bar in width columns. It drops
// metrics, the last first, until the bar keeps MinBarWidth; the bar then
// takes the columns the rest of the frame leaves, up to MaxBarWidth. A row
// that does not fit even without metrics is clipped.
func (p *Progressbar) compact(width int, ms progressMetrics) (ansi.Text, error) {
	for n := range ms.candidates(width) {
		v := p.view(ms[:n])
		label, err := p.look.label.Render(v)
		if err != nil {
			return nil, err
		}
		metrics, err := p.look.metrics.Render(v)
		if err != nil {
			return nil, err
		}
		before, after, err := p.look.around(v, label, metrics)
		if err != nil {
			return nil, err
		}
		bar := p.look.barWidth(width - before.Width() - after.Width())
		if bar < p.look.style.MinBarWidth && n > 0 {
			continue
		}
		return p.look.fill(width, before, bar, after, p.completion()), nil
	}
	return nil, nil
}

// stacked renders the bar row and, below it, the hint row of the metrics
// that fit, each in width columns. The hint drops whole metrics, the last
// first, and is omitted when none fits. The label is shortened, and then
// dropped, before the bar goes below MinBarWidth; a row that does not fit
// even without the label is clipped.
func (p *Progressbar) stacked(width int, ms progressMetrics) ([]ansi.Text, error) {
	hint, n, err := p.look.fitHint(width, ms)
	if err != nil {
		return nil, err
	}
	v := p.view(ms[:n])
	label, err := p.look.label.Render(v)
	if err != nil {
		return nil, err
	}
	for {
		before, after, err := p.look.around(v, label, nil)
		if err != nil {
			return nil, err
		}
		bar := p.look.barWidth(width - before.Width() - after.Width())
		if short := p.look.style.MinBarWidth - bar; short > 0 && len(label) > 0 {
			// one column of what is left goes to the ellipsis
			if keep := label.Width() - short; keep >= 2 {
				label = label.TruncateColumns(keep)
			} else {
				label = nil
			}
			continue
		}
		row := p.look.fill(width, before, bar, after, p.completion())
		if hint.Width() == 0 {
			return []ansi.Text{row}, nil
		}
		return []ansi.Text{row, hint}, nil
	}
}

// byteUnits are the binary units above bytes.
var byteUnits = [...]string{"KiB", "MiB", "GiB", "TiB", "PiB", "EiB"}

// byteSize formats n bytes in binary units: whole bytes below 1 KiB, then
// one decimal, as "512 B" or "1.5 MiB".
func (p *Progressbar) byteSize(n float64) string {
	value, unit := p.byteParts(n)
	return value + " " + unit
}

// byteParts is [Progressbar.byteSize] apart from its unit.
func (p *Progressbar) byteParts(n float64) (value, unit string) {
	if math.Round(n) < 1024 {
		return fmt.Sprintf("%.0f", n), "B"
	}
	n /= 1024
	i := 0
	// move up once the value would print as 1024.0
	for i < len(byteUnits)-1 && math.Round(n*10) >= 1024*10 {
		n /= 1024
		i++
	}
	return fmt.Sprintf("%.1f", n), byteUnits[i]
}

// progressBarMark stands in for the bar while the frame renders. Slots
// cannot emit it, since it is a control character.
const progressBarMark = "\x00"

// progressLook is the theme of one bar, bound to its destination.
type progressLook struct {
	binding                     render.Binding
	style                       theme.Progress
	symbols                     theme.Symbols
	label, metrics, hint, frame render.BoundSlot
}

// bindLook binds the captured theme to the output of the bar. Output
// only: without a lease, it never probes the terminal.
func (p *Progressbar) bindLook(ctx context.Context) (err error) {
	p.look, err = p.bind(term.Default.BindTheme(ctx, p.theme, p.out, nil))
	return err
}

// bind attaches the destination helpers of look to every progress slot.
func (p *Progressbar) bind(look render.Binding) (*progressLook, error) {
	t := p.theme.Templates.Progress
	l := &progressLook{binding: look, style: p.theme.Source.Progress, symbols: p.theme.Source.Symbols}
	var errs [4]error
	l.label, errs[0] = t.Label.Bind(look.Funcs)
	l.metrics, errs[1] = t.Metrics.Bind(look.Funcs)
	l.hint, errs[2] = t.Hint.Bind(look.Funcs)
	l.frame, errs[3] = t.Frame.Bind(look.Funcs)
	return l, errors.Join(errs[:]...)
}

// fitHint renders the hint of the first metrics of ms that fit in width
// columns, the last dropped first, and returns how many it shows. Without
// a fitting metric, the hint is empty and shows none; a hidden hint shows
// all of them. Item labels are shortened before being dropped.
func (l *progressLook) fitHint(width int, ms progressMetrics) (ansi.Text, int, error) {
	if l.hint.Tmpl == nil {
		return nil, len(ms), nil
	}
	pairs := make(render.HintView, len(ms))
	for i, m := range ms {
		pairs[i] = m.pair
	}
	for n := range ms.candidates(width) {
		if n == 0 {
			break
		}
		pairs[n-1] = ms[n-1].pair
		out, err := l.hint.Render(pairs[:n])
		if err != nil {
			return nil, 0, err
		}
		if out.Width() <= width {
			return out, n, nil
		}
	}
	return nil, 0, nil
}

// barWidth bounds the columns left for the bar by MaxBarWidth.
func (l *progressLook) barWidth(cols int) int {
	if l.style.MaxBarWidth > 0 {
		return min(cols, l.style.MaxBarWidth)
	}
	return cols
}

// fill joins the frame around a bar of width cells at completion, clipped
// to cols columns.
func (l *progressLook) fill(cols int, before ansi.Text, width int, after ansi.Text, completion float64) ansi.Text {
	row := slices.Concat(before, l.bar(max(width, 0), completion), after)
	if row.Width() > cols {
		row = row.TruncateColumns(cols)
	}
	return row
}

// around renders the frame of v with the rendered label and metrics, and
// returns it before and after the bar.
func (l *progressLook) around(v progressView, label, metrics ansi.Text) (before, after ansi.Text, err error) {
	v.Label, v.Metrics, v.Bar = label.String(), metrics.String(), progressBarMark
	out, err := l.frame.Execute(v)
	if err != nil {
		return nil, nil, err
	}
	before, after, ok := bytes.Cut(out, []byte(progressBarMark))
	if !ok || bytes.Contains(after, []byte(progressBarMark)) {
		return nil, nil, fmt.Errorf("theme.%s: want the bar once", l.frame.Tmpl.Name())
	}
	for _, part := range [][]byte{before, after} {
		if err := l.frame.Styled(part); err != nil {
			return nil, nil, err
		}
	}
	return before, after, nil
}

// bar draws width cells at completion: the done cells and the head, which
// marks a partly done cell, in the accent role, then the track in the guide
// role.
func (l *progressLook) bar(width int, completion float64) ansi.Text {
	// tolerate rounding, so that 5% of 20 cells is one cell without a head
	const epsilon = 1e-9
	exact := float64(width) * completion
	done := min(width, max(0, int(exact+epsilon)))
	cells := strings.Repeat(l.symbols.BarFill, done)
	if exact-float64(done) > epsilon && done < width {
		cells += l.symbols.BarHead
		done++
	}
	return slices.Concat(
		l.binding.Style(l.binding.Roles.Accent, ansi.Text(cells)),
		l.binding.Style(l.binding.Roles.Guide, ansi.Text(strings.Repeat(l.symbols.BarEmpty, width-done))),
	)
}
