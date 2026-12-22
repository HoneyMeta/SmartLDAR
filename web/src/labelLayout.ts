// Port of server/internal/ldar/layout.go: places labels near markers, avoiding other labels,
// markers, the image border and crossing leader lines. Coordinates in image pixels.

export interface LMarker {
  x: number
  y: number
  w: number
  h: number
  lx?: number | null
  ly?: number | null
}

type Box = [number, number, number, number]
const boxAt = (cx: number, cy: number, w: number, h: number): Box => [cx - w / 2, cy - h / 2, cx + w / 2, cy + h / 2]
function overlap(a: Box, b: Box) {
  const w = Math.min(a[2], b[2]) - Math.max(a[0], b[0])
  const h = Math.min(a[3], b[3]) - Math.max(a[1], b[1])
  return w > 0 && h > 0 ? w * h : 0
}
const outside = (a: Box, W: number, H: number) => (a[2] - a[0]) * (a[3] - a[1]) - overlap(a, [0, 0, W, H])
function cross(p1x: number, p1y: number, p2x: number, p2y: number, q1x: number, q1y: number, q2x: number, q2y: number) {
  const d = (ax: number, ay: number, bx: number, by: number, cx: number, cy: number) => (bx - ax) * (cy - ay) - (by - ay) * (cx - ax)
  const d1 = d(q1x, q1y, q2x, q2y, p1x, p1y), d2 = d(q1x, q1y, q2x, q2y, p2x, p2y)
  const d3 = d(p1x, p1y, p2x, p2y, q1x, q1y), d4 = d(p1x, p1y, p2x, p2y, q2x, q2y)
  return ((d1 > 0 && d2 < 0) || (d1 < 0 && d2 > 0)) && ((d3 > 0 && d4 < 0) || (d3 < 0 && d4 > 0))
}

const dirs: [number, number][] = [[1, 0], [0, -1], [-1, 0], [0, 1], [0.7, -0.7], [-0.7, -0.7], [-0.7, 0.7], [0.7, 0.7],
  [0.92, -0.38], [-0.92, -0.38], [-0.92, 0.38], [0.92, 0.38], [0.38, -0.92], [-0.38, -0.92], [-0.38, 0.92], [0.38, 0.92]]

export function layoutLabels(ms: LMarker[], W: number, H: number, r: number): [number, number][] {
  const out: [number, number][] = ms.map(() => [0, 0])
  const placed: Box[] = []
  const leaders: [number, number, number, number][] = []
  const markerBox = ms.map((m) => boxAt(m.x, m.y, 2 * r + 4, 2 * r + 4))
  const free: number[] = []
  ms.forEach((m, i) => {
    if (m.lx != null && m.ly != null) {
      out[i] = [m.lx, m.ly]
      placed.push(boxAt(m.lx, m.ly, m.w, m.h))
      leaders.push([m.x, m.y, m.lx, m.ly])
    } else free.push(i)
  })
  const crowd = (i: number) => ms.filter((m, j) => j !== i && Math.hypot(m.x - ms[i].x, m.y - ms[i].y) < 4 * ms[i].h).length
  free.sort((a, b) => crowd(b) - crowd(a))
  for (const i of free) {
    const m = ms[i]
    let best: [number, number] = [m.x + r + m.w / 2 + 6, m.y]
    let bestCost = Infinity
    for (let step = 1; step <= 5; step++) {
      for (const d of dirs) {
        const reach = r + 6 + (step - 1) * m.h * 1.2
        const cx = m.x + d[0] * (reach + (m.w / 2) * Math.abs(d[0]))
        const cy = m.y + d[1] * (reach + (m.h / 2) * Math.abs(d[1]))
        const b = boxAt(cx, cy, m.w, m.h)
        let cost = step * m.h * 0.5
        for (const q of placed) cost += overlap(b, q) * 4
        markerBox.forEach((q, j) => { if (j !== i) cost += overlap(b, q) * 6 })
        cost += outside(b, W, H) * 10
        for (const l of leaders) if (cross(m.x, m.y, cx, cy, l[0], l[1], l[2], l[3])) cost += m.w * m.h * 0.6
        if (cost < bestCost) { bestCost = cost; best = [cx, cy] }
      }
      if (bestCost < step * m.h * 0.5 + 1) break
    }
    out[i] = best
    placed.push(boxAt(best[0], best[1], m.w, m.h))
    leaders.push([m.x, m.y, best[0], best[1]])
  }
  return out
}
