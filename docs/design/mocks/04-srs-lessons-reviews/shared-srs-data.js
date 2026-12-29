/* Auto-bundled mock data & helpers for Momiji Slice 1B (04-srs-lessons-reviews)
 * Grounded strictly in internal/srs/dto.go, internal/srs/intro.go, internal/srs/handler.go.
 * Zero invented DTO fields. Zero external CDNs. Strict CSP-safe DOM helpers.
 */
(function () {
  "use strict";

  const ICONS = {
  "entity-radical-hanko": "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 24 24\" width=\"28\" height=\"28\" fill=\"none\"> <g> <path d=\"M12 1.75C18.65 1.75 22.25 5.35 22.25 12C22.25 18.65 18.65 22.25 12 22.25C5.35 22.25 1.75 18.65 1.75 12C1.75 5.35 5.35 1.75 12 1.75Z\" fill=\"var(--entity-seal, currentColor)\" /> </g> <g class=\"hanko-ring\"> <path d=\"M12 3.85C17.3 3.85 20.15 6.7 20.15 12C20.15 17.3 17.3 20.15 12 20.15C6.7 20.15 3.85 17.3 3.85 12C3.85 6.7 6.7 3.85 12 3.85Z\" stroke=\"var(--entity-on-seal, var(--color-bg))\" stroke-width=\"0.95\" stroke-linecap=\"round\" pathLength=\"16\" stroke-dasharray=\"0.22 0.78\" stroke-dashoffset=\"0.11\" /> </g> <g transform=\"translate(12 12) scale(0.62) translate(-12 -12)\"> <path d=\"M12 19.8V9.2\" stroke=\"var(--entity-on-seal, var(--color-bg))\" stroke-width=\"2.29\" stroke-linecap=\"round\" /> <path d=\"M11.8 12.2C11.2 8.4 8.4 6.2 4.5 6.8C5.1 10.5 8.1 12.6 11.8 12.2Z\" fill=\"var(--entity-on-seal, var(--color-bg))\" /> <path d=\"M12.2 9.8C12.8 6 15.6 3.8 19.5 4.4C18.9 8.1 15.9 10.2 12.2 9.8Z\" fill=\"var(--entity-on-seal, var(--color-bg))\" /> <path d=\"M6.4 19.8C8.1 17.4 10 16.4 12 16.4C14 16.4 15.9 17.4 17.6 19.8\" stroke=\"var(--entity-on-seal, var(--color-bg))\" stroke-width=\"2.29\" stroke-linecap=\"round\" /> </g> </svg>",
  "entity-kanji-hanko": "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 24 24\" width=\"28\" height=\"28\" fill=\"none\"> <g> <path d=\"M12 1.75C18.65 1.75 22.25 5.35 22.25 12C22.25 18.65 18.65 22.25 12 22.25C5.35 22.25 1.75 18.65 1.75 12C1.75 5.35 5.35 1.75 12 1.75Z\" fill=\"var(--entity-seal, currentColor)\" /> </g> <g class=\"hanko-ring\"> <path d=\"M12 3.85C17.3 3.85 20.15 6.7 20.15 12C20.15 17.3 17.3 20.15 12 20.15C6.7 20.15 3.85 17.3 3.85 12C3.85 6.7 6.7 3.85 12 3.85Z\" stroke=\"var(--entity-on-seal, var(--color-bg))\" stroke-width=\"0.95\" stroke-linecap=\"round\" pathLength=\"16\" stroke-dasharray=\"0.22 0.78\" stroke-dashoffset=\"0.11\" /> </g> <g transform=\"translate(12 12) scale(0.62) translate(-12 -12)\"> <path d=\"M11.6 3.7C12 4.6 12.2 5.4 12.3 6.2\" stroke=\"var(--entity-on-seal, var(--color-bg))\" stroke-width=\"2.42\" stroke-linecap=\"round\" /> <path d=\"M4.2 8.5C9 8.2 15 7.9 19.8 8.1\" stroke=\"var(--entity-on-seal, var(--color-bg))\" stroke-width=\"2.42\" stroke-linecap=\"round\" /> <path d=\"M15.6 8.3C14.5 13.4 10.6 17.5 4.6 19.9\" stroke=\"var(--entity-on-seal, var(--color-bg))\" stroke-width=\"2.42\" stroke-linecap=\"round\" /> <path d=\"M8.2 9.6C9.6 13.8 13.2 17.4 19.4 19.9\" stroke=\"var(--entity-on-seal, var(--color-bg))\" stroke-width=\"2.42\" stroke-linecap=\"round\" /> </g> </svg>",
  "entity-vocab-hanko": "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 24 24\" width=\"28\" height=\"28\" fill=\"none\"> <g> <path d=\"M12 1.75C18.65 1.75 22.25 5.35 22.25 12C22.25 18.65 18.65 22.25 12 22.25C5.35 22.25 1.75 18.65 1.75 12C1.75 5.35 5.35 1.75 12 1.75Z\" fill=\"var(--entity-seal, currentColor)\" /> </g> <g class=\"hanko-ring\"> <path d=\"M12 3.85C17.3 3.85 20.15 6.7 20.15 12C20.15 17.3 17.3 20.15 12 20.15C6.7 20.15 3.85 17.3 3.85 12C3.85 6.7 6.7 3.85 12 3.85Z\" stroke=\"var(--entity-on-seal, var(--color-bg))\" stroke-width=\"0.95\" stroke-linecap=\"round\" pathLength=\"16\" stroke-dasharray=\"0.22 0.78\" stroke-dashoffset=\"0.11\" /> </g> <g transform=\"translate(12 12) scale(0.62) translate(-12 -12)\"> <g transform=\"rotate(11 12 12)\"> <rect x=\"6.1\" y=\"4.2\" width=\"11.8\" height=\"15.4\" rx=\"2.3\" stroke=\"var(--entity-on-seal, var(--color-bg))\" stroke-width=\"2.23\" /> <circle cx=\"12\" cy=\"7.4\" r=\"1.35\" fill=\"var(--entity-on-seal, var(--color-bg))\" /> <path d=\"M12 10.6V15.3\" stroke=\"var(--entity-on-seal, var(--color-bg))\" stroke-width=\"2.48\" stroke-linecap=\"round\" /> </g> </g> </svg>",
  "entity-radical-seal-sm": "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 24 24\" width=\"16\" height=\"16\" fill=\"none\"> <g> <path d=\"M12 1.75C18.65 1.75 22.25 5.35 22.25 12C22.25 18.65 18.65 22.25 12 22.25C5.35 22.25 1.75 18.65 1.75 12C1.75 5.35 5.35 1.75 12 1.75Z\" fill=\"var(--entity-seal, currentColor)\" stroke=\"none\" /> </g> <g transform=\"translate(12 12) scale(0.76) translate(-12 -12)\"> <path d=\"M12 19.8V9.2\" stroke=\"var(--entity-on-seal, var(--color-bg))\" stroke-width=\"2.07\" stroke-linecap=\"round\" /> <path d=\"M11.8 12.2C11.2 8.4 8.4 6.2 4.5 6.8C5.1 10.5 8.1 12.6 11.8 12.2Z\" fill=\"var(--entity-on-seal, var(--color-bg))\" /> <path d=\"M12.2 9.8C12.8 6 15.6 3.8 19.5 4.4C18.9 8.1 15.9 10.2 12.2 9.8Z\" fill=\"var(--entity-on-seal, var(--color-bg))\" /> <path d=\"M6.4 19.8C8.1 17.4 10 16.4 12 16.4C14 16.4 15.9 17.4 17.6 19.8\" stroke=\"var(--entity-on-seal, var(--color-bg))\" stroke-width=\"2.07\" stroke-linecap=\"round\" /> </g> </svg>",
  "entity-kanji-seal-sm": "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 24 24\" width=\"16\" height=\"16\" fill=\"none\"> <g> <path d=\"M12 1.75C18.65 1.75 22.25 5.35 22.25 12C22.25 18.65 18.65 22.25 12 22.25C5.35 22.25 1.75 18.65 1.75 12C1.75 5.35 5.35 1.75 12 1.75Z\" fill=\"var(--entity-seal, currentColor)\" stroke=\"none\" /> </g> <g transform=\"translate(12 12) scale(0.76) translate(-12 -12)\"> <path d=\"M11.6 3.7C12 4.6 12.2 5.4 12.3 6.2\" stroke=\"var(--entity-on-seal, var(--color-bg))\" stroke-width=\"2.18\" stroke-linecap=\"round\" /> <path d=\"M4.2 8.5C9 8.2 15 7.9 19.8 8.1\" stroke=\"var(--entity-on-seal, var(--color-bg))\" stroke-width=\"2.18\" stroke-linecap=\"round\" /> <path d=\"M15.6 8.3C14.5 13.4 10.6 17.5 4.6 19.9\" stroke=\"var(--entity-on-seal, var(--color-bg))\" stroke-width=\"2.18\" stroke-linecap=\"round\" /> <path d=\"M8.2 9.6C9.6 13.8 13.2 17.4 19.4 19.9\" stroke=\"var(--entity-on-seal, var(--color-bg))\" stroke-width=\"2.18\" stroke-linecap=\"round\" /> </g> </svg>",
  "entity-vocab-seal-sm": "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 24 24\" width=\"16\" height=\"16\" fill=\"none\"> <g> <path d=\"M12 1.75C18.65 1.75 22.25 5.35 22.25 12C22.25 18.65 18.65 22.25 12 22.25C5.35 22.25 1.75 18.65 1.75 12C1.75 5.35 5.35 1.75 12 1.75Z\" fill=\"var(--entity-seal, currentColor)\" stroke=\"none\" /> </g> <g transform=\"translate(12 12) scale(0.76) translate(-12 -12)\"> <g transform=\"rotate(11 12 12)\"> <rect x=\"6.1\" y=\"4.2\" width=\"11.8\" height=\"15.4\" rx=\"2.3\" stroke=\"var(--entity-on-seal, var(--color-bg))\" stroke-width=\"2.02\" /> <circle cx=\"12\" cy=\"7.4\" r=\"1.35\" fill=\"var(--entity-on-seal, var(--color-bg))\" /> <path d=\"M12 10.6V15.3\" stroke=\"var(--entity-on-seal, var(--color-bg))\" stroke-width=\"2.24\" stroke-linecap=\"round\" /> </g> </g> </svg>",
  "position-ashi": "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 24 24\" width=\"18\" height=\"18\" fill=\"none\" stroke=\"currentColor\" stroke-linecap=\"round\" stroke-linejoin=\"round\"> <rect x=\"3.25\" y=\"3\" width=\"17.5\" height=\"7.75\" rx=\"1.75\" stroke-width=\"1.4\" stroke-dasharray=\"2.1 2.2\" opacity=\"0.62\" /> <rect x=\"3\" y=\"14\" width=\"18\" height=\"7\" rx=\"1.75\" fill=\"var(--icon-accent, var(--color-accent))\" fill-opacity=\"0.24\" stroke=\"var(--icon-accent, var(--color-accent))\" stroke-width=\"1.75\" /> </svg>",
  "position-hen": "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 24 24\" width=\"18\" height=\"18\" fill=\"none\" stroke=\"currentColor\" stroke-linecap=\"round\" stroke-linejoin=\"round\"> <rect x=\"3\" y=\"3\" width=\"7\" height=\"18\" rx=\"1.75\" fill=\"var(--icon-accent, var(--color-accent))\" fill-opacity=\"0.24\" stroke=\"var(--icon-accent, var(--color-accent))\" stroke-width=\"1.75\" /> <rect x=\"13.25\" y=\"3.25\" width=\"7.75\" height=\"17.5\" rx=\"1.75\" stroke-width=\"1.4\" stroke-dasharray=\"2.1 2.2\" opacity=\"0.62\" /> </svg>",
  "position-inside": "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 24 24\" width=\"18\" height=\"18\" fill=\"none\" stroke=\"currentColor\" stroke-linecap=\"round\" stroke-linejoin=\"round\"> <rect x=\"3\" y=\"3\" width=\"18\" height=\"18\" rx=\"2.25\" stroke-width=\"1.4\" stroke-dasharray=\"2.1 2.2\" opacity=\"0.62\" /> <rect x=\"7.5\" y=\"7.5\" width=\"9\" height=\"9\" rx=\"1.75\" fill=\"var(--icon-accent, var(--color-accent))\" fill-opacity=\"0.24\" stroke=\"var(--icon-accent, var(--color-accent))\" stroke-width=\"1.75\" /> </svg>",
  "position-kamae": "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 24 24\" width=\"18\" height=\"18\" fill=\"none\" stroke=\"currentColor\" stroke-linecap=\"round\" stroke-linejoin=\"round\"> <path fill-rule=\"evenodd\" fill=\"var(--icon-accent, var(--color-accent))\" fill-opacity=\"0.24\" stroke=\"none\" d=\"M5.25 3h13.5A2.25 2.25 0 0 1 21 5.25v13.5A2.25 2.25 0 0 1 18.75 21H5.25A2.25 2.25 0 0 1 3 18.75V5.25A2.25 2.25 0 0 1 5.25 3Zm4.25 5.25h5A1.25 1.25 0 0 1 15.75 9.5v5a1.25 1.25 0 0 1-1.25 1.25h-5A1.25 1.25 0 0 1 8.25 14.5v-5A1.25 1.25 0 0 1 9.5 8.25Z\" /> <rect x=\"3\" y=\"3\" width=\"18\" height=\"18\" rx=\"2.25\" stroke=\"var(--icon-accent, var(--color-accent))\" stroke-width=\"1.75\" /> <rect x=\"8.25\" y=\"8.25\" width=\"7.5\" height=\"7.5\" rx=\"1.25\" stroke-width=\"1.4\" stroke-dasharray=\"2 2\" opacity=\"0.65\" /> </svg>",
  "position-kanmuri": "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 24 24\" width=\"18\" height=\"18\" fill=\"none\" stroke=\"currentColor\" stroke-linecap=\"round\" stroke-linejoin=\"round\"> <rect x=\"3\" y=\"3\" width=\"18\" height=\"7\" rx=\"1.75\" fill=\"var(--icon-accent, var(--color-accent))\" fill-opacity=\"0.24\" stroke=\"var(--icon-accent, var(--color-accent))\" stroke-width=\"1.75\" /> <rect x=\"3.25\" y=\"13.25\" width=\"17.5\" height=\"7.75\" rx=\"1.75\" stroke-width=\"1.4\" stroke-dasharray=\"2.1 2.2\" opacity=\"0.62\" /> </svg>",
  "position-nyou": "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 24 24\" width=\"18\" height=\"18\" fill=\"none\" stroke=\"currentColor\" stroke-linecap=\"round\" stroke-linejoin=\"round\"> <path fill=\"var(--icon-accent, var(--color-accent))\" fill-opacity=\"0.24\" stroke=\"var(--icon-accent, var(--color-accent))\" stroke-width=\"1.75\" d=\"M4.75 3h2A1.75 1.75 0 0 1 8.5 4.75v9.5a1.25 1.25 0 0 0 1.25 1.25h9.5A1.75 1.75 0 0 1 21 17.25v2A1.75 1.75 0 0 1 19.25 21H4.75A1.75 1.75 0 0 1 3 19.25V4.75A1.75 1.75 0 0 1 4.75 3Z\" /> <rect x=\"11.5\" y=\"3\" width=\"9.5\" height=\"9.5\" rx=\"1.75\" stroke-width=\"1.4\" stroke-dasharray=\"2.1 2.2\" opacity=\"0.62\" /> </svg>",
  "position-standalone": "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 24 24\" width=\"18\" height=\"18\" fill=\"none\" stroke=\"currentColor\" stroke-linecap=\"round\" stroke-linejoin=\"round\"> <rect x=\"3.5\" y=\"3.5\" width=\"17\" height=\"17\" rx=\"2.25\" fill=\"var(--icon-accent, var(--color-accent))\" fill-opacity=\"0.24\" stroke=\"var(--icon-accent, var(--color-accent))\" stroke-width=\"1.75\" /> </svg>",
  "position-tare": "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 24 24\" width=\"18\" height=\"18\" fill=\"none\" stroke=\"currentColor\" stroke-linecap=\"round\" stroke-linejoin=\"round\"> <path fill=\"var(--icon-accent, var(--color-accent))\" fill-opacity=\"0.24\" stroke=\"var(--icon-accent, var(--color-accent))\" stroke-width=\"1.75\" d=\"M4.75 3h14.5A1.75 1.75 0 0 1 21 4.75v2A1.75 1.75 0 0 1 19.25 8.5H9.75A1.25 1.25 0 0 0 8.5 9.75v9.5A1.75 1.75 0 0 1 6.75 21h-2A1.75 1.75 0 0 1 3 19.25V4.75A1.75 1.75 0 0 1 4.75 3Z\" /> <rect x=\"11.5\" y=\"11.5\" width=\"9.5\" height=\"9.5\" rx=\"1.75\" stroke-width=\"1.4\" stroke-dasharray=\"2.1 2.2\" opacity=\"0.62\" /> </svg>",
  "position-tsukuri": "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 24 24\" width=\"18\" height=\"18\" fill=\"none\" stroke=\"currentColor\" stroke-linecap=\"round\" stroke-linejoin=\"round\"> <rect x=\"3\" y=\"3.25\" width=\"7.75\" height=\"17.5\" rx=\"1.75\" stroke-width=\"1.4\" stroke-dasharray=\"2.1 2.2\" opacity=\"0.62\" /> <rect x=\"14\" y=\"3\" width=\"7\" height=\"18\" rx=\"1.75\" fill=\"var(--icon-accent, var(--color-accent))\" fill-opacity=\"0.24\" stroke=\"var(--icon-accent, var(--color-accent))\" stroke-width=\"1.75\" /> </svg>",
  "rikusho-phonetic": "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 24 24\" width=\"18\" height=\"18\" fill=\"none\" stroke=\"currentColor\" stroke-width=\"1.75\" stroke-linecap=\"round\" stroke-linejoin=\"round\"> <rect x=\"3\" y=\"4.5\" width=\"8\" height=\"15\" rx=\"2\" fill=\"currentColor\" fill-opacity=\"0.14\" /> <path d=\"M14.5 9a4.5 4.5 0 0 1 0 6\" stroke=\"var(--icon-accent, var(--color-accent))\" /> <path d=\"M17.75 6a8.25 8.25 0 0 1 0 12\" stroke=\"var(--icon-accent, var(--color-accent))\" /> </svg>",
  "home": "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 24 24\" width=\"18\" height=\"18\" fill=\"none\" stroke=\"currentColor\" stroke-width=\"1.75\" stroke-linecap=\"round\" stroke-linejoin=\"round\"> <path d=\"M3 10.5 12 3l9 7.5\" /> <path d=\"M5 9.5V20h14V9.5\" /> </svg>",
  "info": "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 24 24\" width=\"18\" height=\"18\" fill=\"none\" stroke=\"currentColor\" stroke-width=\"1.75\" stroke-linecap=\"round\" stroke-linejoin=\"round\"> <circle cx=\"12\" cy=\"12\" r=\"9\" /> <path d=\"M12 11.5v4.5\" /> <path d=\"M12 8h.01\" /> </svg>",
  "settings": "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 24 24\" width=\"18\" height=\"18\" fill=\"none\" stroke=\"currentColor\" stroke-width=\"1.75\" stroke-linecap=\"round\" stroke-linejoin=\"round\"> <circle cx=\"12\" cy=\"12\" r=\"3\" /> <path d=\"M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 1 1-2.83 2.83l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 1 1-4 0v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 1 1-2.83-2.83l.06-.06a1.65 1.65 0 0 0 .33-1.82 1.65 1.65 0 0 0-1.51-1H3a2 2 0 1 1 0-4h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 1 1 2.83-2.83l.06.06a1.65 1.65 0 0 0 1.82.33H9a1.65 1.65 0 0 0 1-1.51V3a2 2 0 1 1 4 0v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 1 1 2.83 2.83l-.06.06a1.65 1.65 0 0 0-.33 1.82V9c.26.604.852.997 1.51 1H21a2 2 0 1 1 0 4h-.09a1.65 1.65 0 0 0-1.51 1Z\" /> </svg>",
  "keyboard": "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 24 24\" width=\"18\" height=\"18\" fill=\"none\" stroke=\"currentColor\" stroke-width=\"1.75\" stroke-linecap=\"round\" stroke-linejoin=\"round\"> <rect x=\"2\" y=\"5\" width=\"20\" height=\"14\" rx=\"2\" /> <path d=\"M6 9.5h.01\" /> <path d=\"M10 9.5h.01\" /> <path d=\"M14 9.5h.01\" /> <path d=\"M18 9.5h.01\" /> <path d=\"M7 14.5h10\" /> </svg>",
  "flip-card": "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 24 24\" width=\"18\" height=\"18\" fill=\"none\" stroke=\"currentColor\" stroke-width=\"1.75\" stroke-linecap=\"round\" stroke-linejoin=\"round\"> <path d=\"M4 12h16\" /> <path d=\"M5.5 6.8C7.3 4.6 9.6 3.5 12 3.5s4.7 1.1 6.5 3.3\" /> <path d=\"M18.5 3.8v3h-3\" /> <path d=\"M18.5 17.2c-1.8 2.2-4.1 3.3-6.5 3.3s-4.7-1.1-6.5-3.3\" /> <path d=\"M5.5 20.2v-3h3\" /> </svg>",
  "undo": "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 24 24\" width=\"18\" height=\"18\" fill=\"none\" stroke=\"currentColor\" stroke-width=\"1.75\" stroke-linecap=\"round\" stroke-linejoin=\"round\"> <path d=\"M9 14 4 9l5-5\" /> <path d=\"M4 9h10.5a5.5 5.5 0 0 1 5.5 5.5 5.5 5.5 0 0 1-5.5 5.5H11\" /> </svg>",
  "x-circle": "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 24 24\" width=\"18\" height=\"18\" fill=\"none\" stroke=\"currentColor\" stroke-width=\"1.75\" stroke-linecap=\"round\" stroke-linejoin=\"round\"> <circle cx=\"12\" cy=\"12\" r=\"9\" /> <path d=\"m15 9-6 6\" /> <path d=\"m9 9 6 6\" /> </svg>",
  "check": "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 24 24\" width=\"18\" height=\"18\" fill=\"none\" stroke=\"currentColor\" stroke-width=\"2\" stroke-linecap=\"round\" stroke-linejoin=\"round\"> <path d=\"m5 12.5 4.5 4.5L19 7.5\" /> </svg>",
  "close": "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 24 24\" width=\"16\" height=\"16\" fill=\"none\" stroke=\"currentColor\" stroke-width=\"2\" stroke-linecap=\"round\"> <path d=\"M18 6 6 18\" /> <path d=\"m6 6 12 12\" /> </svg>",
  "minus": "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 24 24\" width=\"18\" height=\"18\" fill=\"none\" stroke=\"currentColor\" stroke-width=\"1.75\" stroke-linecap=\"round\" stroke-linejoin=\"round\"> <path d=\"M5 12h14\" /> </svg>",
  "plus": "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 24 24\" width=\"18\" height=\"18\" fill=\"none\" stroke=\"currentColor\" stroke-width=\"1.75\" stroke-linecap=\"round\" stroke-linejoin=\"round\"> <path d=\"M12 5v14\" /> <path d=\"M5 12h14\" /> </svg>",
  "trash": "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 24 24\" width=\"16\" height=\"16\" fill=\"none\" stroke=\"currentColor\" stroke-width=\"1.75\" stroke-linecap=\"round\" stroke-linejoin=\"round\"> <path d=\"M3 6h18\" /> <path d=\"M8 6V4a1 1 0 0 1 1-1h6a1 1 0 0 1 1 1v2\" /> <path d=\"M6 6l1 14a1 1 0 0 0 1 1h8a1 1 0 0 0 1-1l1-14\" /> <path d=\"M10 11v6\" /> <path d=\"M14 11v6\" /> </svg>",
  "alert": "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 24 24\" width=\"16\" height=\"16\" fill=\"none\" stroke=\"currentColor\" stroke-width=\"2\" stroke-linecap=\"round\" stroke-linejoin=\"round\"> <circle cx=\"12\" cy=\"12\" r=\"9\" /> <path d=\"M12 8v4\" /> <path d=\"M12 16h.01\" /> </svg>",
  "lock": "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 24 24\" width=\"18\" height=\"18\" fill=\"none\" stroke=\"currentColor\" stroke-width=\"1.75\" stroke-linecap=\"round\" stroke-linejoin=\"round\"> <rect x=\"4\" y=\"11\" width=\"16\" height=\"10\" rx=\"2\" /> <path d=\"M8 11V7a4 4 0 0 1 8 0v4\" /> </svg>",
  "arrow-left": "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 24 24\" width=\"18\" height=\"18\" fill=\"none\" stroke=\"currentColor\" stroke-width=\"1.75\" stroke-linecap=\"round\" stroke-linejoin=\"round\"> <path d=\"M19 12H5\" /> <path d=\"m12 19-7-7 7-7\" /> </svg>",
  "arrow-right": "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 24 24\" width=\"18\" height=\"18\" fill=\"none\" stroke=\"currentColor\" stroke-width=\"1.75\" stroke-linecap=\"round\" stroke-linejoin=\"round\"> <path d=\"M5 12h14\" /> <path d=\"m12 5 7 7-7 7\" /> </svg>",
  "chevron-down": "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 24 24\" width=\"18\" height=\"18\" fill=\"none\" stroke=\"currentColor\" stroke-width=\"1.75\" stroke-linecap=\"round\" stroke-linejoin=\"round\"> <path d=\"m6 9 6 6 6-6\" /> </svg>",
  "sliders": "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 24 24\" width=\"18\" height=\"18\" fill=\"none\" stroke=\"currentColor\" stroke-width=\"1.75\" stroke-linecap=\"round\" stroke-linejoin=\"round\"> <path d=\"M4 7h10\" /> <path d=\"M18 7h2\" /> <circle cx=\"16\" cy=\"7\" r=\"2\" fill=\"var(--icon-accent, var(--color-accent))\" fill-opacity=\"0.24\" stroke=\"var(--icon-accent, var(--color-accent))\" /> <path d=\"M4 17h4\" /> <path d=\"M12 17h8\" /> <circle cx=\"10\" cy=\"17\" r=\"2\" fill=\"var(--icon-accent, var(--color-accent))\" fill-opacity=\"0.24\" stroke=\"var(--icon-accent, var(--color-accent))\" /> </svg>",
  "sun": "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 24 24\" width=\"18\" height=\"18\" fill=\"none\" stroke=\"currentColor\" stroke-width=\"1.75\" stroke-linecap=\"round\" stroke-linejoin=\"round\"> <circle cx=\"12\" cy=\"12\" r=\"4\" fill=\"var(--icon-accent, var(--color-accent))\" fill-opacity=\"0.24\" stroke=\"var(--icon-accent, var(--color-accent))\" /> <path d=\"M12 2v2\" /> <path d=\"M12 20v2\" /> <path d=\"m4.93 4.93 1.41 1.41\" /> <path d=\"m17.66 17.66 1.41 1.41\" /> <path d=\"M2 12h2\" /> <path d=\"M20 12h2\" /> <path d=\"m6.34 17.66-1.41 1.41\" /> <path d=\"m19.07 4.93-1.41 1.41\" /> </svg>",
  "moon": "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 24 24\" width=\"18\" height=\"18\" fill=\"none\" stroke=\"currentColor\" stroke-width=\"1.75\" stroke-linecap=\"round\" stroke-linejoin=\"round\"> <path fill=\"var(--icon-accent, var(--color-accent))\" fill-opacity=\"0.24\" stroke=\"var(--icon-accent, var(--color-accent))\" d=\"M20.5 14.5A8.5 8.5 0 0 1 9.5 3.5a8.5 8.5 0 1 0 11 11Z\" /> </svg>",
  "book-open": "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 24 24\" width=\"18\" height=\"18\" fill=\"none\" stroke=\"currentColor\" stroke-width=\"1.75\" stroke-linecap=\"round\" stroke-linejoin=\"round\"> <path d=\"M12 7v14\" /> <path d=\"M3 18a1 1 0 0 1-1-1V4a1 1 0 0 1 1-1h5a4 4 0 0 1 4 4 4 4 0 0 1 4-4h5a1 1 0 0 1 1 1v13a1 1 0 0 1-1 1h-6a3 3 0 0 0-3 3 3 3 0 0 0-3-3Z\" /> </svg>",
  "layers": "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 24 24\" width=\"18\" height=\"18\" fill=\"none\" stroke=\"currentColor\" stroke-width=\"1.75\" stroke-linecap=\"round\" stroke-linejoin=\"round\"> <path d=\"m12 3 9 4.5-9 4.5-9-4.5L12 3Z\" /> <path d=\"m3 12 9 4.5 9-4.5\" /> <path d=\"m3 16.5 9 4.5 9-4.5\" /> </svg>",
  "pencil": "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 24 24\" width=\"18\" height=\"18\" fill=\"none\" stroke=\"currentColor\" stroke-width=\"1.75\" stroke-linecap=\"round\" stroke-linejoin=\"round\"> <path d=\"M17 3a2.83 2.83 0 0 1 4 4L7.5 20.5 2 22l1.5-5.5Z\" /> <path d=\"m15 5 4 4\" /> </svg>",
  "eye": "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 24 24\" width=\"18\" height=\"18\" fill=\"none\" stroke=\"currentColor\" stroke-width=\"1.75\" stroke-linecap=\"round\" stroke-linejoin=\"round\"> <path d=\"M2.5 12s3.5-6.5 9.5-6.5S21.5 12 21.5 12s-3.5 6.5-9.5 6.5S2.5 12 2.5 12Z\" /> <circle cx=\"12\" cy=\"12\" r=\"3\" /> </svg>",
  "eye-off": "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 24 24\" width=\"18\" height=\"18\" fill=\"none\" stroke=\"currentColor\" stroke-width=\"1.75\" stroke-linecap=\"round\" stroke-linejoin=\"round\"> <path d=\"M10.6 5.6A9.7 9.7 0 0 1 12 5.5c6 0 9.5 6.5 9.5 6.5a16.8 16.8 0 0 1-3.2 4\" /> <path d=\"M14.1 14.1a3 3 0 0 1-4.2-4.2\" /> <path d=\"M16.9 16.9A9.3 9.3 0 0 1 12 18.5c-6 0-9.5-6.5-9.5-6.5a16.8 16.8 0 0 1 4.6-4.9\" /> <path d=\"m3 3 18 18\" /> </svg>",
  "redo": "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 24 24\" width=\"18\" height=\"18\" fill=\"none\" stroke=\"currentColor\" stroke-width=\"1.75\" stroke-linecap=\"round\" stroke-linejoin=\"round\"> <path d=\"m15 14 5-5-5-5\" /> <path d=\"M20 9H9.5A5.5 5.5 0 0 0 4 14.5 5.5 5.5 0 0 0 9.5 20H13\" /> </svg>",
  "bookmark-hanko-sm": "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 24 24\" width=\"16\" height=\"16\" fill=\"none\"> <g> <path d=\"M12 1.75C18.65 1.75 22.25 5.35 22.25 12C22.25 18.65 18.65 22.25 12 22.25C5.35 22.25 1.75 18.65 1.75 12C1.75 5.35 5.35 1.75 12 1.75Z\" fill=\"var(--icon-accent, var(--color-accent))\" stroke=\"none\" /> </g> <g transform=\"translate(12 12.1) scale(0.58) translate(-16 -16.3)\" fill=\"var(--hanko-cutout, var(--color-accent-on-fill))\"> <path d=\"M16 22.32 C15.45 23.52 14.41 24.94 11.55 25.4 C11.91 22.49 12.55 21.87 12.09 22.71 C11.12 23.23 8.2 23.63 3.61 21.23 C8.05 18.48 10.52 18.44 10.33 18.85 C9.36 18.58 6.85 16.26 4.81 10.37 C10.75 12.02 12.95 14.34 13.11 14.59 C12.94 13.4 12.88 9.18 16 2.5 C19.12 9.18 19.06 13.4 18.89 14.59 C19.05 14.34 21.25 12.02 27.19 10.37 C25.15 16.26 22.64 18.58 21.67 18.85 C21.48 18.44 23.95 18.48 28.39 21.23 C23.8 23.63 20.88 23.23 19.91 22.71 C19.45 21.87 20.09 22.49 20.45 25.4 C17.59 24.94 16.55 23.52 16 22.32 Z\" /> <path d=\"M16.74 21.83 C16.6 24.64 15.96 27.25 14.82 29.66 Q14.08 30.04 13.88 29.24 C14.88 26.92 15.33 24.44 15.26 21.81 Q16.01 21.19 16.74 21.83 Z\" /> </g> </svg>",
  "momiji-mark": "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 32 32\" width=\"26\" height=\"26\" fill=\"none\"> <g id=\"leaf-blade\"> <path d=\"M16 22.32 C15.45 23.52 14.41 24.94 11.55 25.4 C11.91 22.49 12.55 21.87 12.09 22.71 C11.12 23.23 8.2 23.63 3.61 21.23 C8.05 18.48 10.52 18.44 10.33 18.85 C9.36 18.58 6.85 16.26 4.81 10.37 C10.75 12.02 12.95 14.34 13.11 14.59 C12.94 13.4 12.88 9.18 16 2.5 C19.12 9.18 19.06 13.4 18.89 14.59 C19.05 14.34 21.25 12.02 27.19 10.37 C25.15 16.26 22.64 18.58 21.67 18.85 C21.48 18.44 23.95 18.48 28.39 21.23 C23.8 23.63 20.88 23.23 19.91 22.71 C19.45 21.87 20.09 22.49 20.45 25.4 C17.59 24.94 16.55 23.52 16 22.32 Z\" fill=\"currentColor\" /> </g> <g id=\"leaf-stem\"> <path d=\"M16.74 21.83 C16.6 24.64 15.96 27.25 14.82 29.66 Q14.08 30.04 13.88 29.24 C14.88 26.92 15.33 24.44 15.26 21.81 Q16.01 21.19 16.74 21.83 Z\" fill=\"currentColor\" /> </g> <g id=\"leaf-veins\"> <path d=\"M15.42 21.15 C12.69 21 9.95 20.95 7.21 21.06 C9.76 20.74 12.32 20.5 14.89 20.36 Q15.3 20.49 14.86 20.38 C12.34 18.02 9.95 15.54 7.66 12.98 C10.11 15.35 12.69 17.56 15.37 19.64 Q15.68 20 15.49 19.55 C15.68 15.32 15.87 11.08 16 6.85 C16.13 11.08 16.32 15.32 16.51 19.55 Q16.32 20 16.63 19.64 C19.31 17.56 21.89 15.35 24.34 12.98 C22.05 15.54 19.66 18.02 17.14 20.38 Q16.7 20.49 17.11 20.36 C19.68 20.5 22.24 20.74 24.79 21.06 C22.05 20.95 19.31 21 16.58 21.15 C16.24 21.43 15.76 21.43 15.42 21.15 Z\" fill=\"var(--mark-vein, #580e0e)\" /> </g> </svg>",
  "play": "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 24 24\" width=\"18\" height=\"18\" fill=\"none\" stroke=\"currentColor\" stroke-width=\"1.75\" stroke-linecap=\"round\" stroke-linejoin=\"round\"><path d=\"M6.5 6.95Q6.5 4.75 8.4 5.85L17.1 10.9Q19 12 17.1 13.1L8.4 18.15Q6.5 19.25 6.5 17.05Z\" /></svg>",
  "pause": "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 24 24\" width=\"18\" height=\"18\" fill=\"none\" stroke=\"currentColor\" stroke-width=\"1.75\" stroke-linecap=\"round\" stroke-linejoin=\"round\"><rect x=\"6\" y=\"4.5\" width=\"4\" height=\"15\" rx=\"1.75\" /><rect x=\"14\" y=\"4.5\" width=\"4\" height=\"15\" rx=\"1.75\" /></svg>",
  "skip-forward": "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 24 24\" width=\"18\" height=\"18\" fill=\"none\" stroke=\"currentColor\" stroke-width=\"1.75\" stroke-linecap=\"round\" stroke-linejoin=\"round\"><path d=\"M5.25 7.25Q5.25 5.25 6.9 6.4L13.35 10.85Q15 12 13.35 13.15L6.9 17.6Q5.25 18.75 5.25 16.75Z\" /><path d=\"M18.75 5.5v13\" /></svg>",
  "unlock": "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 24 24\" width=\"18\" height=\"18\" fill=\"none\" stroke=\"currentColor\" stroke-width=\"1.75\" stroke-linecap=\"round\" stroke-linejoin=\"round\"><rect x=\"4\" y=\"11\" width=\"16\" height=\"10\" rx=\"2\" /><path d=\"M8 11V7a4 4 0 0 1 7.2-2.4\" /></svg>",
  "momiji-fallen-leaves": "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 80 80\" width=\"76\" height=\"76\" fill=\"none\" aria-hidden=\"true\"> <!-- Top-down autumn scatter of 6 veined Momiji leaves resting on the ground --> <g transform=\"translate(24 27) rotate(-48) scale(0.96) translate(-16 -16)\" opacity=\"0.84\"> <path d=\"M16 22.32 C15.45 23.52 14.41 24.94 11.55 25.4 C11.91 22.49 12.55 21.87 12.09 22.71 C11.12 23.23 8.2 23.63 3.61 21.23 C8.05 18.48 10.52 18.44 10.33 18.85 C9.36 18.58 6.85 16.26 4.81 10.37 C10.75 12.02 12.95 14.34 13.11 14.59 C12.94 13.4 12.88 9.18 16 2.5 C19.12 9.18 19.06 13.4 18.89 14.59 C19.05 14.34 21.25 12.02 27.19 10.37 C25.15 16.26 22.64 18.58 21.67 18.85 C21.48 18.44 23.95 18.48 28.39 21.23 C23.8 23.63 20.88 23.23 19.91 22.71 C19.45 21.87 20.09 22.49 20.45 25.4 C17.59 24.94 16.55 23.52 16 22.32 Z M15.42 21.15 C12.69 21.03 9.95 20.99 7.05 21.06 C9.72 20.54 12.28 20.3 14.82 20.2 Q14.92 20.19 14.7 20.08 C12.24 17.98 9.86 15.54 7.52 12.86 C10.22 15.2 12.79 17.42 15.32 19.48 Q15.44 19.56 15.4 19.3 C15.58 15.2 15.75 11 16 6.65 C16.25 11 16.42 15.2 16.6 19.3 Q16.56 19.56 16.68 19.48 C19.21 17.42 21.78 15.2 24.48 12.86 C22.14 15.54 19.76 17.98 17.3 20.08 Q17.08 20.19 17.18 20.2 C19.72 20.3 22.28 20.54 24.95 21.06 C22.05 20.99 19.31 21.03 16.58 21.15 C16.24 21.43 15.76 21.43 15.42 21.15 Z\" fill=\"var(--momiji-leaf-5)\" fill-rule=\"evenodd\" /> <path d=\"M16.74 21.83 C16.6 24.64 15.96 27.25 14.82 29.66 Q14.08 30.04 13.88 29.24 C14.88 26.92 15.33 24.44 15.26 21.81 Q16.01 21.19 16.74 21.83 Z\" fill=\"var(--momiji-leaf-5)\" /> </g> <g transform=\"translate(56 23) rotate(68) scale(0.9) translate(-16 -16)\" opacity=\"0.86\"> <path d=\"M16 22.32 C15.45 23.52 14.41 24.94 11.55 25.4 C11.91 22.49 12.55 21.87 12.09 22.71 C11.12 23.23 8.2 23.63 3.61 21.23 C8.05 18.48 10.52 18.44 10.33 18.85 C9.36 18.58 6.85 16.26 4.81 10.37 C10.75 12.02 12.95 14.34 13.11 14.59 C12.94 13.4 12.88 9.18 16 2.5 C19.12 9.18 19.06 13.4 18.89 14.59 C19.05 14.34 21.25 12.02 27.19 10.37 C25.15 16.26 22.64 18.58 21.67 18.85 C21.48 18.44 23.95 18.48 28.39 21.23 C23.8 23.63 20.88 23.23 19.91 22.71 C19.45 21.87 20.09 22.49 20.45 25.4 C17.59 24.94 16.55 23.52 16 22.32 Z M15.42 21.15 C12.69 21.03 9.95 20.99 7.05 21.06 C9.72 20.54 12.28 20.3 14.82 20.2 Q14.92 20.19 14.7 20.08 C12.24 17.98 9.86 15.54 7.52 12.86 C10.22 15.2 12.79 17.42 15.32 19.48 Q15.44 19.56 15.4 19.3 C15.58 15.2 15.75 11 16 6.65 C16.25 11 16.42 15.2 16.6 19.3 Q16.56 19.56 16.68 19.48 C19.21 17.42 21.78 15.2 24.48 12.86 C22.14 15.54 19.76 17.98 17.3 20.08 Q17.08 20.19 17.18 20.2 C19.72 20.3 22.28 20.54 24.95 21.06 C22.05 20.99 19.31 21.03 16.58 21.15 C16.24 21.43 15.76 21.43 15.42 21.15 Z\" fill=\"var(--momiji-leaf-4)\" fill-rule=\"evenodd\" /> <path d=\"M16.74 21.83 C16.6 24.64 15.96 27.25 14.82 29.66 Q14.08 30.04 13.88 29.24 C14.88 26.92 15.33 24.44 15.26 21.81 Q16.01 21.19 16.74 21.83 Z\" fill=\"var(--momiji-leaf-4)\" /> </g> <g transform=\"translate(21 56) rotate(-132) scale(0.84) translate(-16 -16)\" opacity=\"0.88\"> <path d=\"M16 22.32 C15.45 23.52 14.41 24.94 11.55 25.4 C11.91 22.49 12.55 21.87 12.09 22.71 C11.12 23.23 8.2 23.63 3.61 21.23 C8.05 18.48 10.52 18.44 10.33 18.85 C9.36 18.58 6.85 16.26 4.81 10.37 C10.75 12.02 12.95 14.34 13.11 14.59 C12.94 13.4 12.88 9.18 16 2.5 C19.12 9.18 19.06 13.4 18.89 14.59 C19.05 14.34 21.25 12.02 27.19 10.37 C25.15 16.26 22.64 18.58 21.67 18.85 C21.48 18.44 23.95 18.48 28.39 21.23 C23.8 23.63 20.88 23.23 19.91 22.71 C19.45 21.87 20.09 22.49 20.45 25.4 C17.59 24.94 16.55 23.52 16 22.32 Z M15.42 21.15 C12.69 21.03 9.95 20.99 7.05 21.06 C9.72 20.54 12.28 20.3 14.82 20.2 Q14.92 20.19 14.7 20.08 C12.24 17.98 9.86 15.54 7.52 12.86 C10.22 15.2 12.79 17.42 15.32 19.48 Q15.44 19.56 15.4 19.3 C15.58 15.2 15.75 11 16 6.65 C16.25 11 16.42 15.2 16.6 19.3 Q16.56 19.56 16.68 19.48 C19.21 17.42 21.78 15.2 24.48 12.86 C22.14 15.54 19.76 17.98 17.3 20.08 Q17.08 20.19 17.18 20.2 C19.72 20.3 22.28 20.54 24.95 21.06 C22.05 20.99 19.31 21.03 16.58 21.15 C16.24 21.43 15.76 21.43 15.42 21.15 Z\" fill=\"var(--momiji-leaf-3)\" fill-rule=\"evenodd\" /> <path d=\"M16.74 21.83 C16.6 24.64 15.96 27.25 14.82 29.66 Q14.08 30.04 13.88 29.24 C14.88 26.92 15.33 24.44 15.26 21.81 Q16.01 21.19 16.74 21.83 Z\" fill=\"var(--momiji-leaf-3)\" /> </g> <g transform=\"translate(57 52) rotate(138) scale(1.02) translate(-16 -16)\" opacity=\"0.9\"> <path d=\"M16 22.32 C15.45 23.52 14.41 24.94 11.55 25.4 C11.91 22.49 12.55 21.87 12.09 22.71 C11.12 23.23 8.2 23.63 3.61 21.23 C8.05 18.48 10.52 18.44 10.33 18.85 C9.36 18.58 6.85 16.26 4.81 10.37 C10.75 12.02 12.95 14.34 13.11 14.59 C12.94 13.4 12.88 9.18 16 2.5 C19.12 9.18 19.06 13.4 18.89 14.59 C19.05 14.34 21.25 12.02 27.19 10.37 C25.15 16.26 22.64 18.58 21.67 18.85 C21.48 18.44 23.95 18.48 28.39 21.23 C23.8 23.63 20.88 23.23 19.91 22.71 C19.45 21.87 20.09 22.49 20.45 25.4 C17.59 24.94 16.55 23.52 16 22.32 Z M15.42 21.15 C12.69 21.03 9.95 20.99 7.05 21.06 C9.72 20.54 12.28 20.3 14.82 20.2 Q14.92 20.19 14.7 20.08 C12.24 17.98 9.86 15.54 7.52 12.86 C10.22 15.2 12.79 17.42 15.32 19.48 Q15.44 19.56 15.4 19.3 C15.58 15.2 15.75 11 16 6.65 C16.25 11 16.42 15.2 16.6 19.3 Q16.56 19.56 16.68 19.48 C19.21 17.42 21.78 15.2 24.48 12.86 C22.14 15.54 19.76 17.98 17.3 20.08 Q17.08 20.19 17.18 20.2 C19.72 20.3 22.28 20.54 24.95 21.06 C22.05 20.99 19.31 21.03 16.58 21.15 C16.24 21.43 15.76 21.43 15.42 21.15 Z\" fill=\"var(--momiji-leaf-2)\" fill-rule=\"evenodd\" /> <path d=\"M16.74 21.83 C16.6 24.64 15.96 27.25 14.82 29.66 Q14.08 30.04 13.88 29.24 C14.88 26.92 15.33 24.44 15.26 21.81 Q16.01 21.19 16.74 21.83 Z\" fill=\"var(--momiji-leaf-2)\" /> </g> <g transform=\"translate(41 39) rotate(18) scale(1.14) translate(-16 -16)\" opacity=\"0.95\"> <path d=\"M16 22.32 C15.45 23.52 14.41 24.94 11.55 25.4 C11.91 22.49 12.55 21.87 12.09 22.71 C11.12 23.23 8.2 23.63 3.61 21.23 C8.05 18.48 10.52 18.44 10.33 18.85 C9.36 18.58 6.85 16.26 4.81 10.37 C10.75 12.02 12.95 14.34 13.11 14.59 C12.94 13.4 12.88 9.18 16 2.5 C19.12 9.18 19.06 13.4 18.89 14.59 C19.05 14.34 21.25 12.02 27.19 10.37 C25.15 16.26 22.64 18.58 21.67 18.85 C21.48 18.44 23.95 18.48 28.39 21.23 C23.8 23.63 20.88 23.23 19.91 22.71 C19.45 21.87 20.09 22.49 20.45 25.4 C17.59 24.94 16.55 23.52 16 22.32 Z M15.42 21.15 C12.69 21.03 9.95 20.99 7.05 21.06 C9.72 20.54 12.28 20.3 14.82 20.2 Q14.92 20.19 14.7 20.08 C12.24 17.98 9.86 15.54 7.52 12.86 C10.22 15.2 12.79 17.42 15.32 19.48 Q15.44 19.56 15.4 19.3 C15.58 15.2 15.75 11 16 6.65 C16.25 11 16.42 15.2 16.6 19.3 Q16.56 19.56 16.68 19.48 C19.21 17.42 21.78 15.2 24.48 12.86 C22.14 15.54 19.76 17.98 17.3 20.08 Q17.08 20.19 17.18 20.2 C19.72 20.3 22.28 20.54 24.95 21.06 C22.05 20.99 19.31 21.03 16.58 21.15 C16.24 21.43 15.76 21.43 15.42 21.15 Z\" fill=\"var(--momiji-leaf-1)\" fill-rule=\"evenodd\" /> <path d=\"M16.74 21.83 C16.6 24.64 15.96 27.25 14.82 29.66 Q14.08 30.04 13.88 29.24 C14.88 26.92 15.33 24.44 15.26 21.81 Q16.01 21.19 16.74 21.83 Z\" fill=\"var(--momiji-leaf-1)\" /> </g> <g transform=\"translate(39 60) rotate(-74) scale(0.76) translate(-16 -16)\" opacity=\"0.92\"> <path d=\"M16 22.32 C15.45 23.52 14.41 24.94 11.55 25.4 C11.91 22.49 12.55 21.87 12.09 22.71 C11.12 23.23 8.2 23.63 3.61 21.23 C8.05 18.48 10.52 18.44 10.33 18.85 C9.36 18.58 6.85 16.26 4.81 10.37 C10.75 12.02 12.95 14.34 13.11 14.59 C12.94 13.4 12.88 9.18 16 2.5 C19.12 9.18 19.06 13.4 18.89 14.59 C19.05 14.34 21.25 12.02 27.19 10.37 C25.15 16.26 22.64 18.58 21.67 18.85 C21.48 18.44 23.95 18.48 28.39 21.23 C23.8 23.63 20.88 23.23 19.91 22.71 C19.45 21.87 20.09 22.49 20.45 25.4 C17.59 24.94 16.55 23.52 16 22.32 Z M15.42 21.15 C12.69 21.03 9.95 20.99 7.05 21.06 C9.72 20.54 12.28 20.3 14.82 20.2 Q14.92 20.19 14.7 20.08 C12.24 17.98 9.86 15.54 7.52 12.86 C10.22 15.2 12.79 17.42 15.32 19.48 Q15.44 19.56 15.4 19.3 C15.58 15.2 15.75 11 16 6.65 C16.25 11 16.42 15.2 16.6 19.3 Q16.56 19.56 16.68 19.48 C19.21 17.42 21.78 15.2 24.48 12.86 C22.14 15.54 19.76 17.98 17.3 20.08 Q17.08 20.19 17.18 20.2 C19.72 20.3 22.28 20.54 24.95 21.06 C22.05 20.99 19.31 21.03 16.58 21.15 C16.24 21.43 15.76 21.43 15.42 21.15 Z\" fill=\"var(--momiji-leaf-2)\" fill-rule=\"evenodd\" /> <path d=\"M16.74 21.83 C16.6 24.64 15.96 27.25 14.82 29.66 Q14.08 30.04 13.88 29.24 C14.88 26.92 15.33 24.44 15.26 21.81 Q16.01 21.19 16.74 21.83 Z\" fill=\"var(--momiji-leaf-2)\" /> </g> </svg>"
};

  const NEW_SRS_ICON_NAMES = ["play", "pause", "skip-forward", "unlock"];

  const POSITION_META = {
    hen: { icon: "position-hen", label: "Left (Hen)" },
    tsukuri: { icon: "position-tsukuri", label: "Right (Tsukuri)" },
    kanmuri: { icon: "position-kanmuri", label: "Top (Kanmuri)" },
    ashi: { icon: "position-ashi", label: "Bottom (Ashi)" },
    kamae: { icon: "position-kamae", label: "Enclosure (Kamae)" },
    tare: { icon: "position-tare", label: "Top-left (Tare)" },
    nyou: { icon: "position-nyou", label: "Bottom-left (Nyou)" },
    inside: { icon: "position-inside", label: "Inside" },
    standalone: { icon: "position-standalone", label: "Standalone" }
  };

  function getPositionIconName(pos) {
    const key = String(pos || "").toLowerCase();
    return POSITION_META[key] ? POSITION_META[key].icon : "position-standalone";
  }

  function getPositionLabel(pos) {
    const key = String(pos || "").toLowerCase();
    return POSITION_META[key] ? POSITION_META[key].label : String(pos || "Standalone");
  }

  const CARD_TYPE_META = {
    radical_naming: { key: "radical_naming", short: "R", label: "Radical", entity: "radical" },
    kanji_meaning: { key: "kanji_meaning", short: "M", label: "Kanji Meaning", entity: "kanji" },
    kanji_reading: { key: "kanji_reading", short: "Rd", label: "Kanji Reading", entity: "kanji" },
    kanji_writing: { key: "kanji_writing", short: "W", label: "Writing", entity: "kanji" },
    vocab_meaning: { key: "vocab_meaning", short: "VM", label: "Vocab Meaning", entity: "vocab" },
    vocab_reading: { key: "vocab_reading", short: "VR", label: "Vocab Reading", entity: "vocab" }
  };

  const CARD_TYPE_ORDER = [
    "radical_naming",
    "kanji_meaning",
    "kanji_reading",
    "kanji_writing",
    "vocab_meaning",
    "vocab_reading"
  ];

  // Exact Slice 1A SRSSettingsDTO
  const DEFAULT_SETTINGS = {
    fsrsVersion: 6,
    desiredRetention: 0.9,
    maxIntervalDays: 36500,
    enableFuzz: true,
    learningStepMinutes: 15,
    defaultLessonFacetBudget: 10,
    prereqThresholdDays: 0,
    enabledCardTypes: [...CARD_TYPE_ORDER],
    burySiblings: false,
    showGradeTuning: false,
    flipFourButtons: false,
    rolloverHour: 4,
    timezone: "Europe/Berlin",
    isDefault: false
  };

  // Exact Slice 1A SRSDeckCoverageSummaryDTO paired with SRSEnrollmentDTO metadata
  const ENROLLED_DECKS = [
    {
      enrollment: {
        rootCollectionId: "col_genki1_c36",
        title: "Genki I · Ch. 3–6 Core",
        accessible: true,
        primaryLocale: "en",
        enabledLocales: ["en", "de"],
        status: "active",
        priority: 10,
        overrideCardTypes: true,
        enabledCardTypes: ["radical_naming", "kanji_meaning", "kanji_reading", "kanji_writing", "vocab_meaning", "vocab_reading"],
        effectiveCardTypes: ["radical_naming", "kanji_meaning", "kanji_reading", "kanji_writing", "vocab_meaning", "vocab_reading"],
        dailyNewFacetsLimit: 20,
        localeOverride: null
      },
      coverage: {
        collectionId: "col_genki1_c36",
        collectionTitle: "Genki I · Ch. 3–6 Core",
        activeLocale: "en",
        enrolled: true,
        enrollmentStatus: "active",
        totalEntries: 120,
        newEntries: 24,
        inProgressEntries: 12,
        learnedEntries: 54,
        knownEntries: 28,
        suspendedEntries: 2,
        totalActiveFacets: 248,
        newFacets: 58,
        dueReviewFacets: 24,
        learningFacets: 4,
        reviewFacets: 18,
        relearningFacets: 2,
        knownFacets: 62,
        suspendedFacets: 6,
        uniqueActiveCardCount: 42,
        dailyNewFacetsLimit: 20,
        dailyNewFacetsUsed: 10,
        dailyNewFacetsRemaining: 10
      }
    },
    {
      enrollment: {
        rootCollectionId: "col_jlpt_n3_sem",
        title: "JLPT N3 Reading Seminar",
        accessible: true,
        primaryLocale: "en",
        enabledLocales: ["en"],
        status: "active",
        priority: 20,
        overrideCardTypes: true,
        enabledCardTypes: ["kanji_meaning", "kanji_reading", "vocab_meaning", "vocab_reading"],
        effectiveCardTypes: ["kanji_meaning", "kanji_reading", "vocab_meaning", "vocab_reading"],
        dailyNewFacetsLimit: null,
        localeOverride: null
      },
      coverage: {
        collectionId: "col_jlpt_n3_sem",
        collectionTitle: "JLPT N3 Reading Seminar",
        activeLocale: "en",
        enrolled: true,
        enrollmentStatus: "active",
        totalEntries: 240,
        newEntries: 54,
        inProgressEntries: 14,
        learnedEntries: 72,
        knownEntries: 96,
        suspendedEntries: 4,
        totalActiveFacets: 512,
        newFacets: 108,
        dueReviewFacets: 14,
        learningFacets: 2,
        reviewFacets: 11,
        relearningFacets: 1,
        knownFacets: 204,
        suspendedFacets: 9,
        uniqueActiveCardCount: 19,
        dailyNewFacetsLimit: null,
        dailyNewFacetsUsed: 0,
        dailyNewFacetsRemaining: null
      }
    },
    {
      enrollment: {
        rootCollectionId: "col_etym_fall",
        title: "Classical Kanji Etymology (Fall)",
        accessible: true,
        primaryLocale: "en",
        enabledLocales: ["en"],
        status: "paused",
        priority: 30,
        overrideCardTypes: false,
        enabledCardTypes: [],
        effectiveCardTypes: [...CARD_TYPE_ORDER],
        dailyNewFacetsLimit: 10,
        localeOverride: null
      },
      coverage: {
        collectionId: "col_etym_fall",
        collectionTitle: "Classical Kanji Etymology (Fall)",
        activeLocale: "en",
        enrolled: true,
        enrollmentStatus: "paused",
        totalEntries: 45,
        newEntries: 18,
        inProgressEntries: 5,
        learnedEntries: 14,
        knownEntries: 7,
        suspendedEntries: 1,
        totalActiveFacets: 110,
        newFacets: 36,
        dueReviewFacets: 0,
        learningFacets: 0,
        reviewFacets: 0,
        relearningFacets: 0,
        knownFacets: 18,
        suspendedFacets: 2,
        uniqueActiveCardCount: 15,
        dailyNewFacetsLimit: 10,
        dailyNewFacetsUsed: 0,
        dailyNewFacetsRemaining: 10
      }
    },
    {
      enrollment: {
        rootCollectionId: "col_revoked_01",
        title: "",
        accessible: false,
        primaryLocale: "en",
        enabledLocales: ["en"],
        status: "paused",
        priority: 40,
        overrideCardTypes: false,
        enabledCardTypes: [],
        effectiveCardTypes: [...CARD_TYPE_ORDER],
        dailyNewFacetsLimit: null,
        localeOverride: null
      },
      coverage: {
        collectionId: "col_revoked_01",
        collectionTitle: "",
        activeLocale: "en",
        enrolled: true,
        enrollmentStatus: "paused",
        totalEntries: 12,
        newEntries: 4,
        inProgressEntries: 0,
        learnedEntries: 6,
        knownEntries: 2,
        suspendedEntries: 0,
        totalActiveFacets: 24,
        newFacets: 8,
        dueReviewFacets: 0,
        learningFacets: 0,
        reviewFacets: 0,
        relearningFacets: 0,
        knownFacets: 4,
        suspendedFacets: 0,
        uniqueActiveCardCount: 6,
        dailyNewFacetsLimit: null,
        dailyNewFacetsUsed: 0,
        dailyNewFacetsRemaining: null
      }
    }
  ];

  // Exact Slice 1A SRSGlobalSummaryDTO
  const GLOBAL_SUMMARY = {
    availableLessonsCount: 14,
    dueReviewsCount: 38,
    buriedDueCount: 4,
    dueLearningCount: 6,
    dueRelearningCount: 3,
    dueReviewCount: 29,
    totalLearnedCards: 342,
    knownCards: 84,
    suspendedCards: 11,
    reviewsTodayCount: 46,
    lessonsTodayCount: 8,
    nextReviewDueAt: "12:00",
    activeLessonSessionCount: 1,
    activeLessonPreview: {
      sessionId: "ls_active_09",
      phase: "intro",
      sourceCollectionTitle: "Genki I · Ch. 3–6 Core",
      entryCount: 4,
      clearedCards: 3,
      totalCards: 9
    },
    enrolledDecks: ENROLLED_DECKS.map((d) => d.coverage),
    asOf: "2026-12-29T10:50:00+01:00"
  };

  // Exact Slice 1A SRSLessonCandidatesResponseDTO pool
  const LESSON_POOL = [
    {
      entryId: "rad_oto",
      entryKind: "radical",
      display: "音",
      primaryMeaning: "Sound",
      originCollectionId: "col_genki1_c36",
      originLocale: "en",
      facets: [{ cardType: "radical_naming", facetKey: "name", status: "active" }],
      locked: false,
      missingPrerequisites: [],
      coveredByIdenticalKanji: false
    },
    {
      entryId: "kan_mei",
      entryKind: "kanji",
      display: "明",
      primaryMeaning: "Bright",
      originCollectionId: "col_genki1_c36",
      originLocale: "en",
      facets: [
        { cardType: "kanji_meaning", facetKey: "meaning", status: "active" },
        { cardType: "kanji_reading", facetKey: "reading:on", status: "active" },
        { cardType: "kanji_writing", facetKey: "writing", status: "active" }
      ],
      locked: false,
      missingPrerequisites: [],
      coveredByIdenticalKanji: false
    },
    {
      entryId: "voc_tokei",
      entryKind: "vocab",
      display: "時計",
      primaryMeaning: "Clock; watch",
      originCollectionId: "col_genki1_c36",
      originLocale: "en",
      facets: [
        { cardType: "vocab_meaning", facetKey: "meaning", status: "active" },
        { cardType: "vocab_reading", facetKey: "reading:vocab", status: "active" }
      ],
      locked: false,
      missingPrerequisites: [],
      coveredByIdenticalKanji: false
    },
    {
      entryId: "voc_momiji",
      entryKind: "vocab",
      display: "紅葉",
      primaryMeaning: "Autumn leaves",
      originCollectionId: "col_genki1_c36",
      originLocale: "en",
      facets: [
        { cardType: "vocab_meaning", facetKey: "meaning", status: "active" },
        { cardType: "vocab_reading", facetKey: "reading:vocab", status: "active" }
      ],
      locked: false,
      missingPrerequisites: [],
      coveredByIdenticalKanji: false
    },
    {
      entryId: "rad_nichi",
      entryKind: "radical",
      display: "日",
      primaryMeaning: "Sun; day",
      originCollectionId: "col_genki1_c36",
      originLocale: "en",
      facets: [{ cardType: "radical_naming", facetKey: "name", status: "active" }],
      locked: false,
      missingPrerequisites: [],
      coveredByIdenticalKanji: true
    },
    {
      entryId: "voc_setsumei",
      entryKind: "vocab",
      display: "説明",
      primaryMeaning: "Explanation",
      originCollectionId: "col_jlpt_n3_sem",
      originLocale: "en",
      facets: [
        { cardType: "vocab_meaning", facetKey: "meaning", status: "active" },
        { cardType: "vocab_reading", facetKey: "reading:vocab", status: "active" }
      ],
      locked: false,
      missingPrerequisites: [],
      coveredByIdenticalKanji: false
    },
    {
      entryId: "voc_arigatou",
      entryKind: "vocab",
      display: "ありがとう",
      primaryMeaning: "Thank you",
      originCollectionId: "col_genki1_c36",
      originLocale: "en",
      facets: [{ cardType: "vocab_meaning", facetKey: "meaning", status: "active" }],
      locked: false,
      missingPrerequisites: [],
      coveredByIdenticalKanji: false
    },
    {
      entryId: "kan_kyou_h",
      entryKind: "kanji",
      display: "郷",
      primaryMeaning: "Home town",
      originCollectionId: "col_jlpt_n3_sem",
      originLocale: "en",
      facets: [
        { cardType: "kanji_meaning", facetKey: "meaning", status: "active" },
        { cardType: "kanji_reading", facetKey: "reading:on", status: "active" }
      ],
      locked: false,
      missingPrerequisites: [],
      coveredByIdenticalKanji: false
    }
  ];

  const LOCKED_ENTRIES = [
    {
      entryId: "kan_hibiki",
      entryKind: "kanji",
      display: "響",
      primaryMeaning: "Echo; resound",
      originCollectionId: "col_jlpt_n3_sem",
      originLocale: "en",
      facets: [
        { cardType: "kanji_meaning", facetKey: "meaning", status: "active" },
        { cardType: "kanji_reading", facetKey: "reading:on", status: "active" },
        { cardType: "kanji_writing", facetKey: "writing", status: "active" }
      ],
      locked: true,
      missingPrerequisites: [
        { entryId: "rad_oto", entryKind: "radical", display: "音", reason: "unlearned", currentStability: null, requiredStability: null },
        { entryId: "kan_kyou_h", entryKind: "kanji", display: "郷", reason: "below_stability", currentStability: 1.2, requiredStability: 3.0 }
      ],
      coveredByIdenticalKanji: false
    },
    {
      entryId: "voc_ongaku",
      entryKind: "vocab",
      display: "音楽",
      primaryMeaning: "Music",
      originCollectionId: "col_genki1_c36",
      originLocale: "en",
      facets: [
        { cardType: "vocab_meaning", facetKey: "meaning", status: "active" },
        { cardType: "vocab_reading", facetKey: "reading:vocab", status: "active" }
      ],
      locked: true,
      missingPrerequisites: [
        { entryId: "kan_oto", entryKind: "kanji", display: "音", reason: "unlearned", currentStability: null, requiredStability: null }
      ],
      coveredByIdenticalKanji: false
    },
    {
      entryId: "voc_ashita",
      entryKind: "vocab",
      display: "明日",
      primaryMeaning: "Tomorrow",
      originCollectionId: "col_genki1_c36",
      originLocale: "en",
      facets: [
        { cardType: "vocab_meaning", facetKey: "meaning", status: "active" },
        { cardType: "vocab_reading", facetKey: "reading:vocab", status: "active" }
      ],
      locked: true,
      missingPrerequisites: [
        { entryId: "kan_mei", entryKind: "kanji", display: "明", reason: "unlearned", currentStability: null, requiredStability: null }
      ],
      coveredByIdenticalKanji: false
    }
  ];

  // Authentic KanjiVG 109x109 stroke paths extracted read-only from data/momiji.db
  const STROKES_MEI = [
    "M16.75,25.22c0.89,0.89,1.32,2.29,1.32,3.66c0,1.11,0.07,27.44,0,37.63c-0.02,2.32-0.02,3.78-0.02,3.91",
    "M19.29,27.75c5.66-0.81,19.54-2.59,21.22-2.75c1.76-0.17,2.89,1.89,2.75,2.91c-0.23,1.7-0.45,27.34-0.52,36.6c-0.01,1.9-0.02,3.11-0.02,3.29",
    "M19.16,46.97C23.5,46.5,37,45.12,41.77,44.76",
    "M19,66.59c8.5-0.97,14.37-1.59,22.49-2.11",
    "M57.55,16c0.95,1.25,1.09,2.48,1.11,3.5c1.09,49.25-4.41,64.75-17.41,75.75",
    "M59.5,17.98c6.56-1.04,21.76-3.51,23.07-3.73c2.97-0.5,5.21,0.62,5.21,4.5c0,1.49,0.19,50.25,0.19,70.5c0,11.88-7.22,3.5-8.3,2.5",
    "M59.77,39c7.85-1,19.73-2.25,26.95-2.75",
    "M59.25,57.75c6.62-0.62,20-1.5,27.36-2"
  ];

  // RichDoc v1 helper builder
  const th = (text, kind) => ({ type: "text", text, marks: [{ type: "termHighlight", attrs: { kind } }] });
  const tx = (text, marks) => (marks ? { type: "text", text, marks } : { type: "text", text });

  // Exact Slice 1A SRSLessonEntryIntroDTO[]
  // Interleaved WaniKani-style curriculum batch (NOT rigid radical -> kanji -> vocab)
  const INTRO_ENTRIES = [
    {
      position: 0,
      entryId: "kan_mei",
      entryKind: "kanji",
      originCollectionId: "col_genki1_c36",
      originLocale: "en",
      targetFacets: [
        { cardType: "kanji_meaning", facetKey: "meaning" },
        { cardType: "kanji_reading", facetKey: "reading:on" },
        { cardType: "kanji_writing", facetKey: "writing" }
      ],
      steps: [
        { id: "meaning", label: "Components & Meaning" },
        { id: "reading", label: "Reading" },
        { id: "strokes", label: "Strokes & Vocab" }
      ],
      payload: {
        entryKind: "kanji",
        character: "明",
        strokeCount: 8,
        strokePaths: STROKES_MEI,
        jlptLevel: 5,
        joyoGrade: 1,
        components: [
          { componentId: "rad_nichi", kind: "radical", character: "日", slug: "sun", displayName: "Sun", role: "semantic", position: "hen", sortOrder: 1 },
          { componentId: "rad_tsuki", kind: "radical", character: "月", slug: "moon", displayName: "Moon", role: "semantic", position: "tsukuri", sortOrder: 2 }
        ],
        // 明 is a 会意 (semantic) compound of 日 + 月 (no phonetic component)
        activeLocale: "en",
        resolvedMeaningLocale: "en",
        meanings: [
          { text: "Bright", isPrimary: true, source: "base" },
          { text: "Light", isPrimary: false, source: "base" },
          { text: "Clear", isPrimary: false, source: "collection" }
        ],
        userSynonyms: ["well-lit"],
        readings: [
          { reading: "メイ", okurigana: "", isPrimary: true, isJoyo: true, source: "base", type: "on" },
          { reading: "ミョウ", okurigana: "", isPrimary: false, isJoyo: true, source: "base", type: "on" },
          { reading: "あ", okurigana: ".かるい", isPrimary: true, isJoyo: true, source: "base", type: "kun" },
          { reading: "あ", okurigana: ".かり", isPrimary: false, isJoyo: true, source: "base", type: "kun" },
          { reading: "あき", okurigana: ".らか", isPrimary: false, isJoyo: true, source: "base", type: "kun" },
          { reading: "あきら", okurigana: "", isPrimary: false, isJoyo: false, source: "base", type: "nanori" }
        ],
        meaningMnemonic: {
          version: 1,
          type: "doc",
          content: [
            {
              type: "paragraph",
              content: [
                tx("Place the "),
                th("sun (日)", "radical"),
                tx(" right beside the "),
                th("moon (月)", "radical"),
                tx(" — both sky lamps burning together make the whole room unmistakably "),
                tx("bright", [{ type: "bold" }]),
                tx(".")
              ]
            }
          ]
        },
        readingMnemonic: {
          version: 1,
          type: "doc",
          content: [
            {
              type: "paragraph",
              content: [
                tx("When both lamps shine in "),
                th("May", "reading"),
                tx(" ("),
                th("メイ", "reading"),
                tx("), the early morning sky turns "),
                th("あかるい", "reading"),
                tx(" before lecture.")
              ]
            }
          ]
        },
        deckNote: {
          version: 1,
          type: "doc",
          content: [
            {
              type: "paragraph",
              content: [
                tx("Note the irregular time compound "),
                th("明日 (あした)", "vocab"),
                tx(" vs. the regular on’yomi in "),
                th("説明 (せつめい)", "vocab"),
                tx(".")
              ]
            }
          ]
        },
        attachedVocab: [
          {
            entryId: "voc_setsumei",
            displayForm: "説明",
            primaryReading: "せつめい",
            primaryMeaning: "Explanation",
            readings: [
              { kanjiEntryId: "kan_mei", kanjiCharacter: "明", charIndex: 1, readingKana: "めい", readingType: "on", isIrregular: false, reusedFromKanji: true, source: "jmdict" }
            ]
          },
          {
            entryId: "voc_ashita",
            displayForm: "明日",
            primaryReading: "あした",
            primaryMeaning: "Tomorrow",
            readings: [
              { kanjiEntryId: "kan_mei", kanjiCharacter: "明", charIndex: 0, readingKana: "あした", readingType: "vocab", isIrregular: true, reusedFromKanji: false, source: "jmdict" }
            ]
          },
          {
            entryId: "voc_akarui",
            displayForm: "明るい",
            primaryReading: "あかるい",
            primaryMeaning: "Bright; cheerful",
            readings: [
              { kanjiEntryId: "kan_mei", kanjiCharacter: "明", charIndex: 0, readingKana: "あか", readingType: "kun", isIrregular: false, reusedFromKanji: true, source: "jmdict" }
            ]
          }
        ],
        sourceCollectionId: "col_genki1_c36",
        sourceCollectionTitle: "Genki I · Ch. 3–6 Core"
      }
    },
    {
      position: 1,
      entryId: "voc_tokei",
      entryKind: "vocab",
      originCollectionId: "col_genki1_c36",
      originLocale: "en",
      targetFacets: [
        { cardType: "vocab_meaning", facetKey: "meaning" },
        { cardType: "vocab_reading", facetKey: "reading:vocab" }
      ],
      steps: [
        { id: "meaning", label: "Kanji & Meaning" },
        { id: "reading", label: "Reading" }
      ],
      payload: {
        entryKind: "vocab",
        displayForm: "時計",
        primaryReading: "とけい",
        furiganaSegments: [
          { text: "時", ruby: "と" },
          { text: "計", ruby: "けい" }
        ],
        usuallyKana: false,
        activeLocale: "en",
        resolvedMeaningLocale: "en",
        meanings: [
          { text: "Clock", isPrimary: true, source: "base" },
          { text: "Watch", isPrimary: false, source: "base" },
          { text: "Timepiece", isPrimary: false, source: "collection" }
        ],
        userSynonyms: [],
        senses: [
          { sortOrder: 1, pos: ["Noun"], glosses: ["clock", "watch", "timepiece"] }
        ],
        kanji: [
          { entryId: "kan_toki", character: "時", primaryMeaning: "time; hour" },
          { entryId: "kan_kei", character: "計", primaryMeaning: "measure; plan" }
        ],
        kanjiReadingHints: [
          { kanjiEntryId: "kan_toki", kanjiCharacter: "時", charIndex: 0, readingKana: "と", readingType: "vocab", isIrregular: true, reusedFromKanji: false, source: "jmdict" },
          { kanjiEntryId: "kan_kei", kanjiCharacter: "計", charIndex: 1, readingKana: "けい", readingType: "on", isIrregular: false, reusedFromKanji: true, source: "jmdict" }
        ],
        meaningMnemonic: {
          version: 1,
          type: "doc",
          content: [
            {
              type: "paragraph",
              content: [
                tx("An instrument that measures "),
                th("時 (time)", "kanji"),
                tx(" with a "),
                th("計 (gauge)", "kanji"),
                tx(" is simply a "),
                th("clock", "vocab"),
                tx(" or wristwatch.")
              ]
            }
          ]
        },
        readingMnemonic: {
          version: 1,
          type: "doc",
          content: [
            {
              type: "paragraph",
              content: [
                th("計", "kanji"),
                tx(" keeps its standard on’yomi "),
                th("けい", "reading"),
                tx(", while "),
                th("時", "kanji"),
                tx(" shortens from "),
                th("とき", "reading"),
                tx(" to "),
                th("と", "reading"),
                tx(" — think of checking your "),
                th("to-kei", "reading"),
                tx(" before class.")
              ]
            }
          ]
        },
        deckNote: {
          version: 1,
          type: "doc",
          content: [
            {
              type: "paragraph",
              content: [
                tx("Counter pair in Ch. 4: "),
                th("腕時計 (うでどけい)", "vocab"),
                tx(" undergoes rendaku ("),
                th("と → ど", "reading"),
                tx(").")
              ]
            }
          ]
        },
        sourceCollectionId: "col_genki1_c36",
        sourceCollectionTitle: "Genki I · Ch. 3–6 Core"
      }
    },
    {
      position: 2,
      entryId: "rad_oto",
      entryKind: "radical",
      originCollectionId: "col_genki1_c36",
      originLocale: "en",
      targetFacets: [
        { cardType: "radical_naming", facetKey: "name" }
      ],
      steps: [{ id: "meaning", label: "Name & Mnemonic" }],
      payload: {
        entryKind: "radical",
        character: "音",
        slug: "sound",
        japaneseName: "おと",
        strokeCount: 9,
        kangxiNumber: 180,
        positions: ["hen"],
        originKanji: { entryId: "kan_oto", character: "音", primaryMeaning: "sound" },
        activeLocale: "en",
        resolvedMeaningLocale: "en",
        meanings: [
          { text: "Sound", isPrimary: true, source: "base" },
          { text: "Tone", isPrimary: false, source: "collection" }
        ],
        userSynonyms: ["noise"],
        meaningMnemonic: {
          version: 1,
          type: "doc",
          content: [
            {
              type: "paragraph",
              content: [
                tx("A person "),
                th("stand", "radical"),
                tx("ing above the "),
                th("sun", "radical"),
                tx(" sings out a clear "),
                th("sound", "radical"),
                tx(" as dawn breaks across the courtyard.")
              ]
            },
            {
              type: "paragraph",
              content: [
                tx("Watch how "),
                th("音", "kanji"),
                tx(" sits compactly on the left in phono-semantic compounds like "),
                th("韻", "kanji"),
                tx(".")
              ]
            }
          ]
        },
        deckNote: {
          version: 1,
          type: "doc",
          content: [
            {
              type: "paragraph",
              content: [
                tx("Midterm Ch. 5: distinguish "),
                th("音", "radical"),
                tx(" (9 strokes, Kangxi #180) from "),
                th("立", "radical"),
                tx(" + "),
                th("日", "radical"),
                tx(" stacked loosely.")
              ]
            }
          ]
        },
        sourceCollectionId: "col_genki1_c36",
        sourceCollectionTitle: "Genki I · Ch. 3–6 Core"
      }
    },
    {
      position: 3,
      entryId: "voc_momiji",
      entryKind: "vocab",
      originCollectionId: "col_genki1_c36",
      originLocale: "en",
      targetFacets: [
        { cardType: "vocab_meaning", facetKey: "meaning" },
        { cardType: "vocab_reading", facetKey: "reading:vocab" }
      ],
      steps: [
        { id: "meaning", label: "Kanji & Meaning" },
        { id: "reading", label: "Reading" }
      ],
      payload: {
        entryKind: "vocab",
        displayForm: "紅葉",
        primaryReading: "もみじ",
        furiganaSegments: [
          { text: "紅", ruby: "もみ" },
          { text: "葉", ruby: "じ" }
        ],
        usuallyKana: false,
        activeLocale: "en",
        resolvedMeaningLocale: "en",
        meanings: [
          { text: "Autumn leaves", isPrimary: true, source: "base" },
          { text: "Japanese maple", isPrimary: false, source: "base" },
          { text: "Fall colors", isPrimary: false, source: "collection" }
        ],
        userSynonyms: [],
        senses: [
          { sortOrder: 1, pos: ["Noun"], glosses: ["autumn leaves", "autumn foliage", "Japanese maple"] }
        ],
        kanji: [
          { entryId: "kan_kurenai", character: "紅", primaryMeaning: "crimson; deep red" },
          { entryId: "kan_ha", character: "葉", primaryMeaning: "leaf; foliage" }
        ],
        kanjiReadingHints: [
          { kanjiEntryId: "kan_kurenai", kanjiCharacter: "紅", charIndex: 0, readingKana: "もみ", readingType: "vocab", isIrregular: true, reusedFromKanji: false, source: "jmdict" },
          { kanjiEntryId: "kan_ha", kanjiCharacter: "葉", charIndex: 1, readingKana: "じ", readingType: "vocab", isIrregular: true, reusedFromKanji: false, source: "jmdict" }
        ],
        meaningMnemonic: {
          version: 1,
          type: "doc",
          content: [
            {
              type: "paragraph",
              content: [
                tx("Crimson "),
                th("紅 (red)", "kanji"),
                tx(" "),
                th("葉 (leaves)", "kanji"),
                tx(" drifting down the Tatsutagawa stream signal "),
                th("autumn foliage", "vocab"),
                tx(" — the namesake of Momiji.")
              ]
            }
          ]
        },
        readingMnemonic: {
          version: 1,
          type: "doc",
          content: [
            {
              type: "paragraph",
              content: [
                tx("Here the pair takes a classic "),
                th("jukujikun", "reading"),
                tx(" reading "),
                th("もみじ", "reading"),
                tx(" (from verb "),
                th("もみつ", "reading"),
                tx(", “to turn crimson”). Contrast with on’yomi "),
                th("こうよう", "reading"),
                tx(" for autumn foliage in general.")
              ]
            }
          ]
        },
        deckNote: {
          version: 1,
          type: "doc",
          content: [
            {
              type: "paragraph",
              content: [
                tx("Cultural note: "),
                th("紅葉狩り (もみじがり)", "vocab"),
                tx(" refers to autumn leaf-viewing excursions.")
              ]
            }
          ]
        },
        sourceCollectionId: "col_genki1_c36",
        sourceCollectionTitle: "Genki I · Ch. 3–6 Core"
      }
    }
  ];

  // Exact Slice 1A SRSLessonGraduationResultDTO preview
  const GRADUATION_PREVIEW = {
    graduatedCount: 8,
    skippedCount: 0,
    firstDueAt: "in 15m",
    cards: [
      { cardId: "gc_01", entryId: "kan_mei", entryKind: "kanji", display: "明", facetKey: "meaning", cardType: "kanji_meaning", dueAt: "in 15m", skippedAlreadyLearned: false },
      { cardId: "gc_02", entryId: "kan_mei", entryKind: "kanji", display: "明", facetKey: "reading:on", cardType: "kanji_reading", dueAt: "in 15m", skippedAlreadyLearned: false },
      { cardId: "gc_03", entryId: "kan_mei", entryKind: "kanji", display: "明", facetKey: "writing", cardType: "kanji_writing", dueAt: "in 15m", skippedAlreadyLearned: false },
      { cardId: "gc_04", entryId: "voc_tokei", entryKind: "vocab", display: "時計", facetKey: "meaning", cardType: "vocab_meaning", dueAt: "in 15m", skippedAlreadyLearned: false },
      { cardId: "gc_05", entryId: "voc_tokei", entryKind: "vocab", display: "時計", facetKey: "reading:vocab", cardType: "vocab_reading", dueAt: "in 15m", skippedAlreadyLearned: false },
      { cardId: "gc_06", entryId: "rad_oto", entryKind: "radical", display: "音", facetKey: "name", cardType: "radical_naming", dueAt: "in 15m", skippedAlreadyLearned: false },
      { cardId: "gc_07", entryId: "voc_momiji", entryKind: "vocab", display: "紅葉", facetKey: "meaning", cardType: "vocab_meaning", dueAt: "in 15m", skippedAlreadyLearned: false },
      { cardId: "gc_08", entryId: "voc_momiji", entryKind: "vocab", display: "紅葉", facetKey: "reading:vocab", cardType: "vocab_reading", dueAt: "in 15m", skippedAlreadyLearned: false }
    ]
  };

  // Learn-Check interleaved quiz preview
  const QUIZ_PREVIEW = {
    sessionId: "ls_active_09",
    phase: "quiz",
    progress: {
      totalCards: 8,
      clearedCards: 4,
      remainingCards: 4,
      firstTryCorrectCards: 3,
      totalAttempts: 5
    },
    currentCard: {
      id: "lc_05",
      cardType: "kanji_reading",
      facetKey: "reading:on",
      entryId: "kan_mei",
      entryKind: "kanji",
      display: "明",
      promptCue: "On’yomi",
      placeholder: "カタカナ / ひらがな",
      expectedPrimary: "メイ",
      expectedAll: ["メイ", "ミョウ"],
      hint: "Both sun (日) and moon (月) shining in May.",
      status: "pending",
      attemptCount: 0,
      wrongCount: 0
    },
    upcomingCards: [
      { id: "lc_06", entryId: "voc_tokei", entryKind: "vocab", cardType: "vocab_meaning", display: "時計", label: "Meaning" },
      { id: "lc_07", entryId: "rad_oto", entryKind: "radical", cardType: "radical_naming", display: "音", label: "Radical" },
      { id: "lc_08", entryId: "kan_mei", entryKind: "kanji", cardType: "kanji_writing", display: "明", label: "Writing" }
    ]
  };

  // Exact Slice 1A SRSReviewCardDTO scenarios for Surface 4
  const REVIEW_SCENARIOS = {
    "typed-correct": {
      id: "typed-correct",
      label: "Typed · Pass (Good)",
      cardId: "card_rev_01",
      entryId: "kan_mei",
      introEntryId: "kan_mei",
      entryKind: "kanji",
      cardType: "kanji_meaning",
      facetKey: "meaning",
      promptCue: "Meaning",
      heroDisplay: "明",
      heroKind: "single",
      modality: "typed",
      isKana: false,
      fsrsState: "review",
      stability: 4.12,
      difficulty: 4.8,
      reps: 3,
      lapses: 0,
      step: 0,
      autoRating: "good",
      settledOutcome: "correct",
      typedValue: "bright",
      summaryBadge: null,
      mistakeDelayActive: false,
      synonymCandidate: null,
      primaryAnswer: "Bright",
      secondaryAnswers: ["Light", "Clear"],
      readings: [
        { type: "On’yomi", value: "メイ · ミョウ" },
        { type: "Kun’yomi", value: "あ.かるい · あ.かり · あき.らか" }
      ],
      components: [
        { kind: "radical", char: "日", name: "Sun", pos: "hen" },
        { kind: "radical", char: "月", name: "Moon", pos: "tsukuri" }
      ],
      mnemonic: "Place the sun (日) right beside the moon (月) — both sky lamps burning together make the whole room unmistakably bright.",
      deckNote: "Irregular compound: 明日 (あした) vs. regular 説明 (せつめい).",
      intervalPreviews: {
        again: { rating: "again", nextState: "relearning", intervalSeconds: 900, label: "15m" },
        hard: { rating: "hard", nextState: "review", intervalSeconds: 86400, label: "1d" },
        good: { rating: "good", nextState: "review", intervalSeconds: 345600, label: "4d" },
        easy: { rating: "easy", nextState: "review", intervalSeconds: 604800, label: "7d" }
      },
      diff: null
    },
    "typed-wrong": {
      id: "typed-wrong",
      label: "Typed · Wrong + Delay",
      cardId: "card_rev_02",
      entryId: "voc_momiji",
      introEntryId: "voc_momiji",
      entryKind: "vocab",
      cardType: "vocab_meaning",
      facetKey: "meaning",
      promptCue: "Meaning",
      heroDisplay: "紅葉",
      heroRuby: [{ text: "紅", ruby: "もみ" }, { text: "葉", ruby: "じ" }],
      heroKind: "vocab",
      modality: "typed",
      isKana: false,
      fsrsState: "review",
      stability: 2.8,
      difficulty: 6.1,
      reps: 4,
      lapses: 1,
      step: 0,
      autoRating: "again",
      settledOutcome: "incorrect",
      typedValue: "red leaves",
      summaryBadge: null,
      mistakeDelayActive: true,
      mistakeDelayMs: 1500,
      synonymCandidate: "red leaves",
      primaryAnswer: "Autumn leaves",
      secondaryAnswers: ["Autumn foliage", "Fall colors"],
      readings: [
        { type: "Reading", value: "もみじ" }
      ],
      components: [
        { kind: "kanji", char: "紅", name: "crimson" },
        { kind: "kanji", char: "葉", name: "leaf" }
      ],
      mnemonic: "Crimson (紅) leaves (葉) turning across Tatsutagawa maples: classic jukujikun reading もみじ.",
      deckNote: "Accepts either “autumn leaves” or “Japanese maple” in Ch. 6.",
      intervalPreviews: {
        again: { rating: "again", nextState: "relearning", intervalSeconds: 900, label: "15m" },
        hard: { rating: "hard", nextState: "review", intervalSeconds: 86400, label: "1d" },
        good: { rating: "good", nextState: "review", intervalSeconds: 259200, label: "3d" },
        easy: { rating: "easy", nextState: "review", intervalSeconds: 518400, label: "6d" }
      },
      diff: [
        { status: "wrong", text: "red" },
        { status: "hit", text: "leaves" },
        { status: "missing", text: "autumn" }
      ]
    },
    "writing-misses": {
      id: "writing-misses",
      label: "Writing · Pass (2 misses)",
      cardId: "card_rev_03",
      entryId: "kan_mei",
      introEntryId: "kan_mei",
      entryKind: "kanji",
      cardType: "kanji_writing",
      facetKey: "writing",
      promptCue: "Writing",
      heroDisplay: "明",
      heroKind: "single",
      modality: "writing",
      isKana: false,
      fsrsState: "review",
      stability: 3.6,
      difficulty: 5.2,
      reps: 2,
      lapses: 0,
      step: 0,
      autoRating: "good",
      settledOutcome: "correct",
      typedValue: "",
      summaryBadge: "2 misses",
      missCount: 2,
      mistakeDelayActive: false,
      synonymCandidate: null,
      primaryAnswer: "Bright",
      secondaryAnswers: ["Light"],
      strokePaths: STROKES_MEI,
      readings: [
        { type: "On’yomi", value: "メイ · ミョウ" },
        { type: "Kun’yomi", value: "あ.かるい" }
      ],
      components: [
        { kind: "radical", char: "日", name: "Sun", pos: "hen" },
        { kind: "radical", char: "月", name: "Moon", pos: "tsukuri" }
      ],
      mnemonic: "Draw the left sun box (日, strokes 1–4) cleanly before the sweeping moon (月, strokes 5–8).",
      deckNote: "Ch. 4 writing check: finish 日 before sweeping 月.",
      intervalPreviews: {
        again: { rating: "again", nextState: "relearning", intervalSeconds: 900, label: "15m" },
        hard: { rating: "hard", nextState: "review", intervalSeconds: 86400, label: "1d" },
        good: { rating: "good", nextState: "review", intervalSeconds: 345600, label: "4d" },
        easy: { rating: "easy", nextState: "review", intervalSeconds: 604800, label: "7d" }
      },
      diff: null
    },
    "flip": {
      id: "flip",
      label: "Flip · Self-Grade",
      cardId: "card_rev_04",
      entryId: "voc_tokei",
      introEntryId: "voc_tokei",
      entryKind: "vocab",
      cardType: "vocab_meaning",
      facetKey: "meaning",
      promptCue: "Meaning",
      heroDisplay: "時計",
      heroRuby: [{ text: "時", ruby: "と" }, { text: "計", ruby: "けい" }],
      heroKind: "vocab",
      modality: "flip",
      isKana: false,
      fsrsState: "review",
      stability: 5.04,
      difficulty: 4.3,
      reps: 5,
      lapses: 0,
      step: 0,
      autoRating: null,
      settledOutcome: null,
      typedValue: "",
      summaryBadge: null,
      mistakeDelayActive: false,
      synonymCandidate: null,
      primaryAnswer: "Clock; watch",
      secondaryAnswers: ["Timepiece"],
      readings: [
        { type: "Reading", value: "とけい" }
      ],
      components: [
        { kind: "kanji", char: "時", name: "time" },
        { kind: "kanji", char: "計", name: "measure" }
      ],
      mnemonic: "Measures 時 (time) with a 計 (gauge) — irregular 時 reading と + regular 計 reading けい.",
      deckNote: "Counter pair: 腕時計 (うでどけい) takes rendaku.",
      intervalPreviews: {
        again: { rating: "again", nextState: "relearning", intervalSeconds: 900, label: "15m" },
        hard: { rating: "hard", nextState: "review", intervalSeconds: 172800, label: "2d" },
        good: { rating: "good", nextState: "review", intervalSeconds: 432000, label: "5d" },
        easy: { rating: "easy", nextState: "review", intervalSeconds: 777600, label: "9d" }
      },
      diff: null
    }
  };

  function icon(name, className) {
    const raw = ICONS[name];
    if (!raw) return document.createTextNode("");
    const span = document.createElement("span");
    span.className = className ? "svg-host " + className : "svg-host ui-icon";
    span.setAttribute("aria-hidden", "true");
    span.innerHTML = raw;
    return span;
  }

  function el(tag, attrs, ...children) {
    const node = document.createElement(tag);
    if (attrs) {
      for (const [k, v] of Object.entries(attrs)) {
        if (v === undefined || v === null || v === false) continue;
        if (k === "class") node.className = v;
        else if (k === "text") node.textContent = v;
        else if (k === "dataset") {
          for (const [dk, dv] of Object.entries(v)) {
            if (dv !== undefined && dv !== null) node.dataset[dk] = String(dv);
          }
        } else if (k.startsWith("on") && typeof v === "function") {
          node.addEventListener(k.slice(2).toLowerCase(), v);
        } else if (v === true) {
          node.setAttribute(k, "");
        } else {
          node.setAttribute(k, String(v));
        }
      }
    }
    for (const c of children.flat()) {
      if (c === null || c === undefined || c === false) continue;
      node.appendChild(typeof c === "string" ? document.createTextNode(c) : c);
    }
    return node;
  }

  function renderRichDoc(doc) {
    const root = el("div", { class: "richdoc" });
    if (!doc || !Array.isArray(doc.content)) return root;
    for (const block of doc.content) {
      if (block.type === "paragraph") {
        const p = el("p", { class: "richdoc-p" });
        for (const inline of block.content || []) {
          p.appendChild(renderInline(inline));
        }
        root.appendChild(p);
      } else if (block.type === "bulletList") {
        const ul = el("ul", { class: "richdoc-list" });
        for (const li of block.content || []) {
          const item = el("li");
          for (const inner of li.content || []) {
            if (inner.type === "paragraph") {
              for (const inline of inner.content || []) item.appendChild(renderInline(inline));
            }
          }
          ul.appendChild(item);
        }
        root.appendChild(ul);
      } else if (block.type === "blockquote") {
        const bq = el("blockquote", { class: "richdoc-quote" });
        for (const inner of block.content || []) {
          if (inner.type === "paragraph") {
            const p = el("p");
            for (const inline of inner.content || []) p.appendChild(renderInline(inline));
            bq.appendChild(p);
          }
        }
        root.appendChild(bq);
      }
    }
    return root;
  }

  function renderInline(node) {
    if (node.type === "hardBreak") return el("br");
    let out = document.createTextNode(node.text || "");
    const marks = Array.isArray(node.marks) ? node.marks : [];
    for (const mark of marks) {
      if (mark.type === "bold") out = el("strong", null, out);
      else if (mark.type === "italic") out = el("em", null, out);
      else if (mark.type === "code") out = el("code", null, out);
      else if (mark.type === "termHighlight") {
        const kind = (mark.attrs && mark.attrs.kind) || "kanji";
        out = el("mark", { class: "term-highlight", dataset: { kind } }, out);
      }
    }
    return out;
  }

  function renderFurigana(segments, opts) {
    const dense = opts && opts.dense;
    const span = el("span", { class: dense ? "ruby-dense" : undefined, lang: "ja" });
    for (const seg of segments) {
      if (seg.ruby) {
        span.appendChild(el("ruby", null, seg.text, el("rp", null, "("), el("rt", null, seg.ruby), el("rp", null, ")")));
      } else {
        span.appendChild(document.createTextNode(seg.text));
      }
    }
    return span;
  }

  function createGuidedTrace(strokes, character, initialPass, opts) {
    const compact = Boolean(opts && opts.compactSelector);
    const useCompactDots = compact && strokes.length <= 14;
    let pass = typeof initialPass === "number" ? initialPass : 0;
    let activeStroke = 0;
    let userStrokes = [];
    let drawing = null;

    const wrap = el("div", { class: "intro-trace-widget" });
    const modeDefs = [
      { label: "Guided", hint: "Outline & start dot" },
      { label: "Ghost", hint: "Faint trace" },
      { label: "Free", hint: "Blank grid" }
    ];
    let passBtns = [];
    let passStrip = null;
    let modeTrigger = null;
    let modeTriggerLabel = null;
    let modePop = null;
    let modeMenuItems = [];

    if (compact) {
      const popId = "lk-trace-mode-pop-" + Math.random().toString(36).slice(2, 7);
      modeTriggerLabel = el("span", null, modeDefs[pass].label);
      modeTrigger = el("button", {
        type: "button",
        class: "btn btn-secondary btn-sm lk-trace-mode-btn",
        popovertarget: popId,
        "aria-label": "Trace guidance mode",
        "aria-haspopup": "menu"
      }, modeTriggerLabel, icon("chevron-down", "icon-sm"));
      modeTrigger.style.anchorName = "--" + popId;

      modeMenuItems = modeDefs.map((m, idx) =>
        el("button", {
          type: "button",
          role: "menuitemradio",
          class: "lk-trace-menu-item",
          "aria-checked": idx === pass ? "true" : "false",
          onClick: () => {
            pass = idx;
            userStrokes = [];
            if (pass === 0) activeStroke = Math.min(activeStroke, strokes.length - 1);
            modePop.hidePopover();
            updateUI();
          }
        },
          el("span", { class: "lk-trace-menu-copy" },
            el("span", { class: "lk-trace-menu-label" }, m.label),
            el("span", { class: "lk-trace-menu-hint" }, m.hint)
          ),
          el("span", { class: "lk-trace-menu-check", "aria-hidden": "true" }, icon("check", "icon-sm"))
        )
      );

      modePop = el("div", {
        id: popId,
        class: "lk-popover-panel lk-trace-menu",
        popover: "auto",
        role: "menu",
        "aria-label": "Trace guidance mode"
      }, modeMenuItems);
      modePop.style.positionAnchor = "--" + popId;
    } else {
      passStrip = el("div", { class: "btn-strip intro-pass-strip", role: "group", "aria-label": "Trace guidance level" });
      const passLabels = ["Pass 1 · Guided", "Pass 2 · Ghost", "Pass 3 · Free"];
      passBtns = passLabels.map((lbl, idx) =>
        el("button", {
          type: "button",
          class: "btn-strip-item intro-pass-btn",
          "aria-pressed": idx === pass ? "true" : "false",
          onClick: () => {
            pass = idx;
            userStrokes = [];
            if (pass === 0) activeStroke = Math.min(activeStroke, strokes.length - 1);
            updateUI();
          }
        }, lbl)
      );
      passBtns.forEach((b) => passStrip.appendChild(b));
    }

    const frame = el("div", { class: "intro-trace-frame", role: "group", "aria-label": "Guided stroke trace canvas for " + character });
    const svgNS = "http://www.w3.org/2000/svg";
    const svg = document.createElementNS(svgNS, "svg");
    svg.setAttribute("viewBox", "-2 -2 113 113");
    svg.setAttribute("class", "intro-trace-svg");
    svg.setAttribute("aria-hidden", "true");

    const chV = document.createElementNS(svgNS, "line");
    chV.setAttribute("x1", "54.5"); chV.setAttribute("y1", "4"); chV.setAttribute("x2", "54.5"); chV.setAttribute("y2", "105");
    chV.setAttribute("class", "trace-crosshair");
    const chH = document.createElementNS(svgNS, "line");
    chH.setAttribute("x1", "4"); chH.setAttribute("y1", "54.5"); chH.setAttribute("x2", "105"); chH.setAttribute("y2", "54.5");
    chH.setAttribute("class", "trace-crosshair");
    const borderRect = document.createElementNS(svgNS, "rect");
    borderRect.setAttribute("x", "2"); borderRect.setAttribute("y", "2");
    borderRect.setAttribute("width", "105"); borderRect.setAttribute("height", "105");
    borderRect.setAttribute("rx", "10"); borderRect.setAttribute("class", "trace-inner-box");
    svg.append(borderRect, chV, chH);

    const ghostLayer = document.createElementNS(svgNS, "g");
    const priorLayer = document.createElementNS(svgNS, "g");
    const activeLayer = document.createElementNS(svgNS, "g");
    const userLayer = document.createElementNS(svgNS, "g");
    svg.append(ghostLayer, priorLayer, activeLayer, userLayer);

    const statusLine = el("p", {
      class: useCompactDots ? "visually-hidden" : "intro-trace-status",
      "aria-live": "polite"
    });
    const dotRow = (!compact || useCompactDots)
      ? el("div", { class: "intro-stroke-dots", "aria-label": "Stroke progress" })
      : null;
    const dots = dotRow
      ? strokes.map((_, i) => el("span", { class: "stroke-dot", dataset: { state: "pending" }, title: "Stroke " + (i + 1) }))
      : [];
    if (dotRow) dots.forEach((d) => dotRow.appendChild(d));

    function svgPoint(ev) {
      const r = svg.getBoundingClientRect();
      return {
        x: ((ev.clientX - r.left) / r.width) * 113 - 2,
        y: ((ev.clientY - r.top) / r.height) * 113 - 2
      };
    }

    frame.addEventListener("pointerdown", (ev) => {
      if (ev.button !== 0 && ev.pointerType === "mouse") return;
      ev.preventDefault();
      frame.setPointerCapture(ev.pointerId);
      drawing = [svgPoint(ev)];
      renderUserStrokes();
    });
    frame.addEventListener("pointermove", (ev) => {
      if (!drawing) return;
      ev.preventDefault();
      drawing.push(svgPoint(ev));
      renderUserStrokes();
    });
    function finishStroke() {
      if (!drawing) return;
      if (drawing.length > 2) {
        userStrokes.push(drawing);
        if (activeStroke < strokes.length) activeStroke += 1;
      }
      drawing = null;
      updateUI();
    }
    frame.addEventListener("pointerup", finishStroke);
    frame.addEventListener("pointercancel", () => { drawing = null; renderUserStrokes(); });

    function renderUserStrokes() {
      userLayer.textContent = "";
      const all = drawing ? [...userStrokes, drawing] : userStrokes;
      for (const pts of all) {
        if (pts.length < 2) continue;
        const d = pts.map((p, i) => (i === 0 ? "M" : "L") + p.x.toFixed(1) + "," + p.y.toFixed(1)).join(" ");
        const path = document.createElementNS(svgNS, "path");
        path.setAttribute("d", d);
        path.setAttribute("class", "trace-user-stroke");
        userLayer.appendChild(path);
      }
    }

    function firstPoint(pathD) {
      const m = pathD.match(/^M\s*(-?\d+(?:\.\d+)?)[,\s]+(-?\d+(?:\.\d+)?)/);
      return m ? { x: Number(m[1]), y: Number(m[2]) } : null;
    }

    function updateUI() {
      passBtns.forEach((b, idx) => b.setAttribute("aria-pressed", idx === pass ? "true" : "false"));
      if (compact) {
        if (modeTriggerLabel) modeTriggerLabel.textContent = modeDefs[pass].label;
        modeMenuItems.forEach((item, idx) => {
          const checked = idx === pass;
          item.setAttribute("aria-checked", checked ? "true" : "false");
          const chk = item.querySelector(".lk-trace-menu-check");
          if (chk) chk.style.visibility = checked ? "visible" : "hidden";
        });
      }
      ghostLayer.textContent = "";
      priorLayer.textContent = "";
      activeLayer.textContent = "";

      if (pass === 0) {
        strokes.forEach((d, i) => {
          const p = document.createElementNS(svgNS, "path");
          p.setAttribute("d", d);
          if (i < activeStroke) {
            p.setAttribute("class", "trace-prior-stroke");
            priorLayer.appendChild(p);
          } else if (i === activeStroke) {
            p.setAttribute("class", "trace-active-stroke");
            activeLayer.appendChild(p);
            const pt = firstPoint(d);
            if (pt) {
              const halo = document.createElementNS(svgNS, "circle");
              halo.setAttribute("cx", String(pt.x));
              halo.setAttribute("cy", String(pt.y));
              halo.setAttribute("r", "5.2");
              halo.setAttribute("class", "trace-start-halo");
              const dot = document.createElementNS(svgNS, "circle");
              dot.setAttribute("cx", String(pt.x));
              dot.setAttribute("cy", String(pt.y));
              dot.setAttribute("r", "3.4");
              dot.setAttribute("class", "trace-start-dot");
              activeLayer.append(halo, dot);
            }
          } else {
            p.setAttribute("class", "trace-upcoming-stroke");
            ghostLayer.appendChild(p);
          }
        });
      } else if (pass === 1) {
        strokes.forEach((d) => {
          const p = document.createElementNS(svgNS, "path");
          p.setAttribute("d", d);
          p.setAttribute("class", "trace-ghost-stroke");
          ghostLayer.appendChild(p);
        });
      }
      renderUserStrokes();

      dots.forEach((d, i) => {
        if (i < activeStroke) d.dataset.state = "done";
        else if (i === activeStroke) d.dataset.state = "active";
        else d.dataset.state = "pending";
      });

      const doneText = activeStroke >= strokes.length
        ? "All " + strokes.length + " strokes complete"
        : "Stroke " + (activeStroke + 1) + " of " + strokes.length;
      if (compact && !useCompactDots) {
        statusLine.textContent = Math.min(activeStroke + 1, strokes.length) + " / " + strokes.length;
      } else {
        const modeHint = compact
          ? modeDefs[pass].label
          : (pass === 0 ? "Guided outline" : pass === 1 ? "Faint ghost trace" : "Freehand check");
        statusLine.textContent = modeHint + " · " + doneText;
      }
    }

    const tools = el("div", { class: "intro-trace-tools" },
      compact ? modeTrigger : null,
      el("button", {
        type: "button", class: "btn btn-secondary btn-sm",
        onClick: () => {
          if (activeStroke < strokes.length) activeStroke += 1;
          else if (pass < 2) { pass += 1; activeStroke = 0; userStrokes = []; }
          else { pass = 0; activeStroke = 0; userStrokes = []; }
          updateUI();
        }
      }, icon("arrow-right", "icon-sm"), "Step"),
      el("button", {
        type: "button", class: "btn btn-secondary btn-sm",
        onClick: () => {
          if (userStrokes.length > 0) userStrokes.pop();
          if (activeStroke > 0) activeStroke -= 1;
          updateUI();
        }
      }, icon("undo", "icon-sm"), "Undo"),
      el("button", {
        type: "button", class: "btn btn-ghost btn-sm",
        onClick: () => { userStrokes = []; activeStroke = 0; updateUI(); }
      }, "Clear")
    );

    frame.appendChild(svg);
    if (compact) {
      wrap.append(...[frame, dotRow, statusLine, tools, modePop].filter(Boolean));
    } else {
      wrap.append(passStrip, frame, dotRow, statusLine, tools);
    }
    updateUI();
    return wrap;
  }

  function wireDialog(dialog) {
    if (!dialog) return;
    dialog.addEventListener("close", () => {
      dialog.returnValue = "";
    });
    if (!("closedBy" in HTMLDialogElement.prototype) && dialog.getAttribute("closedby") === "any") {
      let pressedOutside = false;
      const isOutside = (e) => {
        const r = dialog.getBoundingClientRect();
        return e.clientX < r.left || e.clientX > r.right || e.clientY < r.top || e.clientY > r.bottom;
      };
      dialog.addEventListener("pointerdown", (e) => { pressedOutside = isOutside(e); });
      dialog.addEventListener("pointerup", (e) => {
        if (pressedOutside && isOutside(e)) dialog.close();
      });
    }
  }

  function createUnenrollDialog(onConfirm) {
    let currentDeck = ENROLLED_DECKS[0];
    const titleId = "unenroll-title-" + Math.random().toString(36).slice(2, 7);
    const suspendCb = el("input", { type: "checkbox", id: "cb-" + titleId, class: "check-input" });
    const deckNameEl = el("strong");
    const uniqueCountEl = el("span");
    const uniqueNoteEl = el("p", { class: "dialog-muted" });

    const dialog = el("dialog", {
      class: "srs-dialog",
      closedby: "any",
      "aria-labelledby": titleId
    },
      el("form", { method: "dialog", class: "srs-dialog-form" },
        el("div", { class: "srs-dialog-head" },
          el("h1", { id: titleId, class: "srs-dialog-title" }, "Un-enroll deck?"),
          el("button", { type: "submit", value: "cancel", class: "btn-icon", "aria-label": "Close dialog" }, icon("close", "icon-sm"))
        ),
        el("div", { class: "srs-dialog-body" },
          el("p", { class: "prose" },
            "Remove ", deckNameEl, " from your active SRS queue. Already-learned cards stay in your personal reviews by default."
          ),
          el("label", { class: "check-row", for: "cb-" + titleId },
            suspendCb,
            el("span", { class: "check-label" },
              "Also suspend ", uniqueCountEl, " unique cards"
            )
          ),
          uniqueNoteEl
        ),
        el("div", { class: "srs-dialog-foot" },
          el("button", { type: "submit", value: "cancel", class: "btn btn-ghost", autofocus: true }, "Cancel"),
          el("button", {
            type: "submit",
            value: "unenroll",
            class: "btn btn-danger",
            onClick: () => {
              if (typeof onConfirm === "function") {
                onConfirm(currentDeck, suspendCb.checked);
              }
            }
          }, icon("trash", "icon-sm"), "Un-enroll")
        )
      )
    );
    wireDialog(dialog);

    return {
      element: dialog,
      open(deckItem) {
        currentDeck = deckItem;
        const isRevoked = !deckItem.enrollment.accessible;
        deckNameEl.textContent = isRevoked ? "Revoked shared deck" : deckItem.enrollment.title;
        const uniq = deckItem.coverage.uniqueActiveCardCount;
        uniqueCountEl.textContent = String(uniq);
        uniqueNoteEl.textContent = uniq > 0
          ? "Shared cards also enrolled in other active decks remain untouched."
          : "No unique active cards belong solely to this deck.";
        suspendCb.checked = false;
        suspendCb.disabled = uniq === 0;
        dialog.showModal();
      }
    };
  }

  function applyTheme(theme) {
    const meta = document.querySelector('meta[name="color-scheme"]');
    if (!meta) return;
    if (theme === "dark" || theme === "light") {
      meta.setAttribute("content", theme);
      document.documentElement.dataset.theme = theme;
    } else {
      meta.setAttribute("content", "light dark");
      delete document.documentElement.dataset.theme;
    }
  }

  function getInitialParams() {
    const p = new URLSearchParams(window.location.search);
    if (p.get("chrome") === "0") document.documentElement.dataset.chrome = "0";
    const theme = p.get("theme");
    if (theme === "light" || theme === "dark") applyTheme(theme);
    return {
      surface: p.get("surface") || "dashboard",
      theme: theme || (window.matchMedia("(prefers-color-scheme: dark)").matches ? "dark" : "light"),
      reviewState: p.get("reviewState") || "typed-correct",
      showTuning: p.get("showTuning") === "1",
      flip4: p.get("flip4") === "1",
      introEntry: p.get("introEntry") || "kan_mei",
      introPhase: p.get("introPhase") || "intro",
      dialog: p.get("dialog") === "1",
      picker: p.get("picker") === "1",
      includeLocked: p.get("includeLocked") === "1",
      deckView: p.get("deckView") === "1"
    };
  }

  function listenThemeMessages(cb) {
    window.addEventListener("message", (ev) => {
      if (!ev.data || typeof ev.data !== "object") return;
      if (ev.data.type === "momiji-mock-theme") applyTheme(ev.data.theme);
      if (typeof cb === "function") cb(ev.data);
    });
  }

  function wireTablist(tablist) {
    if (!tablist) return;
    const tabs = Array.from(tablist.querySelectorAll('[role="tab"]'));
    const panels = tabs.map((t) => tablist.parentElement.querySelector('[aria-labelledby="' + t.id + '"]')).filter(Boolean);

    function activate(tab, moveFocus) {
      tabs.forEach((t, idx) => {
        const selected = t === tab;
        t.setAttribute("aria-selected", selected ? "true" : "false");
        t.toggleAttribute("focusgroupstart", selected);
        if (!("focusGroup" in HTMLElement.prototype)) {
          t.setAttribute("tabindex", selected ? "0" : "-1");
        }
        const panel = panels[idx];
        if (panel) {
          if (selected) {
            panel.removeAttribute("hidden");
            panel.setAttribute("tabindex", "0");
          } else {
            panel.setAttribute("hidden", "until-found");
            panel.removeAttribute("tabindex");
          }
        }
      });
      if (moveFocus) tab.focus();
      tab.scrollIntoView({ block: "nearest", inline: "nearest" });
    }

    tabs.forEach((tab, idx) => {
      tab.addEventListener("click", () => activate(tab, false));
      tab.addEventListener("keydown", (e) => {
        if (e.key === "ArrowRight") {
          e.preventDefault();
          activate(tabs[(idx + 1) % tabs.length], true);
        } else if (e.key === "ArrowLeft") {
          e.preventDefault();
          activate(tabs[(idx - 1 + tabs.length) % tabs.length], true);
        } else if (e.key === "Home") {
          e.preventDefault();
          activate(tabs[0], true);
        } else if (e.key === "End") {
          e.preventDefault();
          activate(tabs[tabs.length - 1], true);
        }
      });
    });

    panels.forEach((panel, idx) => {
      panel.addEventListener("beforematch", () => {
        if (tabs[idx]) activate(tabs[idx], false);
      });
    });
  }

  window.__MOMIJI_AUDIT__ = function () {
    const vw = document.documentElement.clientWidth;
    const sw = document.documentElement.scrollWidth;
    const overflowX = Math.max(0, sw - vw);
    const interactive = Array.from(document.querySelectorAll("button, a[href], input:not([type=hidden]), select, summary, [role=tab]"));
    const undersizedTargets = [];
    for (const node of interactive) {
      if (node.closest(".mock-toolbar")) continue;
      const cs = getComputedStyle(node);
      if (cs.display === "none" || cs.visibility === "hidden") continue;
      const r = node.getBoundingClientRect();
      if (r.width === 0 || r.height === 0) continue;
      if (r.width < 43.5 || r.height < 43.5) {
        undersizedTargets.push({
          tag: node.tagName.toLowerCase(),
          text: (node.textContent || node.getAttribute("aria-label") || "").trim().slice(0, 32),
          w: Math.round(r.width),
          h: Math.round(r.height)
        });
      }
    }
    const loadedFonts = [];
    if (document.fonts) {
      for (const f of document.fonts) {
        if (f.status === "loaded" && !loadedFonts.includes(f.family)) {
          loadedFonts.push(f.family);
        }
      }
    }
    return {
      surface: document.body.dataset.surface || "",
      theme: document.documentElement.dataset.theme || "system",
      viewport: { width: window.innerWidth, height: window.innerHeight },
      overflowX,
      undersizedCount: undersizedTargets.length,
      undersizedTargets: undersizedTargets.slice(0, 12),
      loadedFonts
    };
  };

  // Canonical progressive step-by-step KanjiVG strip (matches StrokeOrderDiagram.tsx)
  // Zero visible step numerals; warm dotted 2x2 crosshair; viewBox "-2 -2 113 113"; Sumi prior + Vermilion active + haloed start dot
  function createStrokeOrderStrip(strokes, character) {
    const cleaned = (strokes || []).map((s) => String(s || "").trim()).filter(Boolean);
    if (cleaned.length === 0) return document.createTextNode("");
    const svgNS = "http://www.w3.org/2000/svg";
    const list = el("ol", {
      class: "srs-stroke-grid",
      "aria-label": "Stroke order for " + (character || "kanji")
    });
    const firstPoint = (pathD) => {
      const m = pathD.match(/^M\s*(-?\d+(?:\.\d+)?)[,\s]+(-?\d+(?:\.\d+)?)/);
      return m ? { x: Number(m[1]), y: Number(m[2]) } : null;
    };
    cleaned.forEach((activeD, stepIdx) => {
      const li = el("li", { class: "srs-stroke-tile" });
      const sr = el("span", { class: "visually-hidden" }, "Step " + (stepIdx + 1) + " of " + cleaned.length);
      const svg = document.createElementNS(svgNS, "svg");
      svg.setAttribute("viewBox", "-2 -2 113 113");
      svg.setAttribute("class", "srs-stroke-svg");
      svg.setAttribute("aria-hidden", "true");

      const chV = document.createElementNS(svgNS, "line");
      chV.setAttribute("x1", "54.5"); chV.setAttribute("y1", "4"); chV.setAttribute("x2", "54.5"); chV.setAttribute("y2", "105");
      chV.setAttribute("class", "srs-stroke-crosshair");
      const chH = document.createElementNS(svgNS, "line");
      chH.setAttribute("x1", "4"); chH.setAttribute("y1", "54.5"); chH.setAttribute("x2", "105"); chH.setAttribute("y2", "54.5");
      chH.setAttribute("class", "srs-stroke-crosshair");
      svg.append(chV, chH);

      for (let i = 0; i < stepIdx; i++) {
        const p = document.createElementNS(svgNS, "path");
        p.setAttribute("d", cleaned[i]);
        p.setAttribute("class", "srs-stroke-prior");
        svg.appendChild(p);
      }

      const active = document.createElementNS(svgNS, "path");
      active.setAttribute("d", activeD);
      active.setAttribute("class", "srs-stroke-active");
      svg.appendChild(active);

      const pt = firstPoint(activeD);
      if (pt) {
        const halo = document.createElementNS(svgNS, "circle");
        halo.setAttribute("cx", String(pt.x)); halo.setAttribute("cy", String(pt.y));
        halo.setAttribute("r", "5.0"); halo.setAttribute("class", "srs-stroke-halo");
        const dot = document.createElementNS(svgNS, "circle");
        dot.setAttribute("cx", String(pt.x)); dot.setAttribute("cy", String(pt.y));
        dot.setAttribute("r", "3.4"); dot.setAttribute("class", "srs-stroke-dot");
        svg.append(halo, dot);
      }

      li.append(sr, svg);
      list.appendChild(li);
    });
    return list;
  }

  function divider(variant) {
    const cls = variant === "inset" ? "srs-divider srs-divider-inset" : "srs-divider";
    return el("hr", { class: cls, "aria-hidden": "true" });
  }

  window.MOMIJI_SRS_MOCK = {
    ICONS,
    NEW_SRS_ICON_NAMES,
    POSITION_META,
    getPositionIconName,
    getPositionLabel,
    CARD_TYPE_META,
    CARD_TYPE_ORDER,
    DEFAULT_SETTINGS,
    ENROLLED_DECKS,
    GLOBAL_SUMMARY,
    LESSON_POOL,
    LOCKED_ENTRIES,
    STROKES_MEI,
    INTRO_ENTRIES,
    GRADUATION_PREVIEW,
    QUIZ_PREVIEW,
    REVIEW_SCENARIOS,
    icon,
    divider,
    el,
    renderRichDoc,
    renderFurigana,
    createGuidedTrace,
    createStrokeOrderStrip,
    wireDialog,
    createUnenrollDialog,
    wireTablist,
    applyTheme,
    getInitialParams,
    listenThemeMessages
  };
})();
