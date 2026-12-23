import { useEffect, useRef } from 'react'
import L from 'leaflet'
import 'leaflet/dist/leaflet.css'

// 1.2 workshop location map: read-only pin over OpenStreetMap tiles.
// Coordinates come from the backend (Nominatim geocoding at save time);
// this component only displays them. Vanilla Leaflet, no react-leaflet:
// one display map does not need a binding layer. Null coordinates render
// nothing — the fail-soft path, no empty grey box.
export function WorkshopMap({ latitude, longitude, name, address, district, division }) {
  const containerRef = useRef(null)

  useEffect(() => {
    if (latitude == null || longitude == null || !containerRef.current) return undefined
    const map = L.map(containerRef.current, { scrollWheelZoom: false })
      .setView([latitude, longitude], 13)
    L.tileLayer('https://tile.openstreetmap.org/{z}/{x}/{y}.png', {
      maxZoom: 19,
      attribution: '&copy; <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a> contributors',
    }).addTo(map)
    // Div marker instead of Leaflet's default icon: default icon asset
    // paths break under Vite bundling, and this matches the design tokens.
    const marker = L.marker([latitude, longitude], {
      icon: L.divIcon({
        className: '',
        html: '<span style="display:block;width:18px;height:18px;border-radius:9999px;background:#2563eb;border:3px solid #ffffff;box-shadow:0 1px 4px rgba(13,32,57,0.45)"></span>',
        iconSize: [18, 18],
        iconAnchor: [9, 9],
      }),
    }).addTo(map)
    const popup = [name, address, [district, division].filter(Boolean).join(', ')]
      .filter(Boolean)
    if (popup.length) {
      const el = document.createElement('div')
      popup.forEach((line, index) => {
        const p = document.createElement(index === 0 ? 'strong' : 'div')
        p.textContent = line
        el.appendChild(p)
      })
      marker.bindPopup(el)
    }
    return () => map.remove()
  }, [latitude, longitude, name, address, district, division])

  if (latitude == null || longitude == null) return null

  const locationLine = [district, division].filter(Boolean).join(', ')
  return (
    <section aria-label="Workshop location" className="overflow-hidden rounded-2xl border border-line bg-white">
      <div className="flex flex-wrap items-baseline justify-between gap-2 px-6 pt-5">
        <h3 className="text-lg font-semibold text-navy">Location</h3>
        {locationLine && <p className="text-sm text-muted">{locationLine}</p>}
      </div>
      <div ref={containerRef} className="mt-4 h-72 w-full" role="img"
        aria-label={`Map showing ${name || 'workshop'}${address ? ` at ${address}` : ''}`} />
      <p className="px-6 py-3 text-xs text-muted">
        Map data &copy; OpenStreetMap contributors. Location geocoded from the workshop address.
      </p>
    </section>
  )
}
