package browser

import (
	"context"
	"fmt"
	"math"
	"math/rand"
	"time"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/dom"
	"github.com/chromedp/cdproto/input"
	"github.com/chromedp/chromedp"
)

// Point represents a 2D coordinate
type Point struct {
	X, Y float64
}

// cubicBezier calculates a point on a cubic Bezier curve
func cubicBezier(t float64, p0, p1, p2, p3 Point) Point {
	return Point{
		X: math.Pow(1-t, 3)*p0.X + 3*math.Pow(1-t, 2)*t*p1.X + 3*(1-t)*math.Pow(t, 2)*p2.X + math.Pow(t, 3)*p3.X,
		Y: math.Pow(1-t, 3)*p0.Y + 3*math.Pow(1-t, 2)*t*p1.Y + 3*(1-t)*math.Pow(t, 2)*p2.Y + math.Pow(t, 3)*p3.Y,
	}
}

// generatePath creates a slice of points representing a human-like mouse path
func generatePath(start, end Point, steps int) []Point {
	path := make([]Point, steps)

	// Control points for Bezier curve
	dist := math.Hypot(end.X-start.X, end.Y-start.Y)
	offset := dist * 0.2 // Control points offset factor

	p1 := Point{
		X: start.X + (end.X-start.X)*0.2 + (rand.Float64()-0.5)*offset,
		Y: start.Y + (end.Y-start.Y)*0.2 + (rand.Float64()-0.5)*offset,
	}
	p2 := Point{
		X: start.X + (end.X-start.X)*0.8 + (rand.Float64()-0.5)*offset,
		Y: start.Y + (end.Y-start.Y)*0.8 + (rand.Float64()-0.5)*offset,
	}

	for i := 0; i < steps; i++ {
		t := float64(i) / float64(steps-1)
		// Apply easing to t for variable speed (start fast, slow down at end - easeOut)
		easedT := 1 - math.Pow(1-t, 3)

		pt := cubicBezier(easedT, start, p1, p2, end)

		// Add jitter
		if i > 0 && i < steps-1 {
			pt.X += (rand.Float64() - 0.5) * 2 // +/- 1px jitter
			pt.Y += (rand.Float64() - 0.5) * 2
		}

		path[i] = pt
	}
	return path
}

// HumanClick simulates a human-like mouse movement and click on an element
func HumanClick(xpath string) chromedp.Action {
	return chromedp.ActionFunc(func(ctx context.Context) error {
		// 1. Get element node ID using chromedp
		var nodes []*cdp.Node
		if err := chromedp.Run(ctx, chromedp.Nodes(xpath, &nodes, chromedp.BySearch)); err != nil {
			return fmt.Errorf("element not found: %s: %w", xpath, err)
		}
		if len(nodes) == 0 {
			return fmt.Errorf("element not found: %s", xpath)
		}
		nodeID := nodes[0].NodeID

		// 2. Get box model
		var box *dom.BoxModel
		if err := chromedp.Run(ctx, chromedp.ActionFunc(func(ctx context.Context) error {
			var err error
			box, err = dom.GetBoxModel().WithNodeID(nodeID).Do(ctx)
			return err
		})); err != nil {
			return fmt.Errorf("failed to get box model: %w", err)
		}

		content := box.Content
		// Content is [x1, y1, x2, y2, x3, y3, x4, y4] (quad)
		if len(content) < 8 {
			return fmt.Errorf("invalid box content length: %d", len(content))
		}

		// Calculate center from the quad
		minX, minY := content[0], content[1]
		maxX, maxY := content[0], content[1]

		for i := 0; i < len(content); i += 2 {
			if content[i] < minX {
				minX = content[i]
			}
			if content[i] > maxX {
				maxX = content[i]
			}
			if content[i+1] < minY {
				minY = content[i+1]
			}
			if content[i+1] > maxY {
				maxY = content[i+1]
			}
		}

		centerX := (minX + maxX) / 2
		centerY := (minY + maxY) / 2

		width := maxX - minX
		height := maxY - minY

		// Add some random offset within the element
		targetX := centerX + (rand.Float64()-0.5)*width*0.8
		targetY := centerY + (rand.Float64()-0.5)*height*0.8

		// 3. Get current mouse position (mocked)
		startX := 10.0 + rand.Float64()*50.0
		startY := 10.0 + rand.Float64()*50.0

		startPoint := Point{X: startX, Y: startY}
		endPoint := Point{X: targetX, Y: targetY}

		// 4. Generate path
		steps := 20 + rand.Intn(10) // 20-30 steps
		pathNodes := generatePath(startPoint, endPoint, steps)

		// 5. Move mouse
		for _, p := range pathNodes {
			// Dispatch mouseMoved
			action := input.DispatchMouseEvent(input.MouseMoved, p.X, p.Y)
			if err := action.Do(ctx); err != nil {
				return fmt.Errorf("failed to move mouse: %w", err)
			}

			// Sleep small amount to simulate human speed variability
			time.Sleep(time.Duration(5+rand.Intn(10)) * time.Millisecond)
		}

		// 6. Click
		// MousePressed
		if err := input.DispatchMouseEvent(input.MousePressed, targetX, targetY).
			WithButton(input.Left).
			WithClickCount(1).
			Do(ctx); err != nil {
			return fmt.Errorf("failed to press mouse: %w", err)
		}

		// Short delay between press and release
		time.Sleep(time.Duration(50+rand.Intn(100)) * time.Millisecond)

		// MouseReleased
		if err := input.DispatchMouseEvent(input.MouseReleased, targetX, targetY).
			WithButton(input.Left).
			WithClickCount(1).
			Do(ctx); err != nil {
			return fmt.Errorf("failed to release mouse: %w", err)
		}

		return nil
	})
}
