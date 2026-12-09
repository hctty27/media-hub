# MP interface design system

Adapted from the free [Spotify design system](https://getdesign.md/spotify/design-md) via GetDesign. This is a project-specific adaptation, not a reproduction of Spotify. Keep the existing MP logo and crimson identity.

## Visual foundations
- Content-first dark palette: canvas #121212, surface #181818, raised #222222, border #343434.
- Primary text #f7f7f7; secondary text #b3b3b3.
- MP primary action #b52b43, hover #a8213b, accent text and dark focus #f0aab6. White text on primary actions. Reserve status colors for semantic meaning.
- Retain the existing local font stack, including Chinese fallbacks. Use 14px for common UI, 12px for metadata, bold section headings. No external font dependency.
- 8px standard surface radius; pill radius for public search and buttons; round icon controls. Maintain compact spacing using 8/12/16/24px increments.
- Avoid decorative shadows, heavy filters, new promotional sections, and unnecessary animation. Respect reduced-motion preferences.

## Implementation
- Public and age confirmation tokens are scoped in frontend/src/styles/design-v2.css.
- Admin tokens are scoped in frontend/src/styles/admin.css; preserve light, dark and system themes. Admin controls retain practical rectangular shapes.
- Preserve all routes, search and category behavior, media layout, age confirmation, publication permissions and API contracts.
- Preserve mobile breakpoints and two-column public card grid; use at least 44px touch targets for mobile navigation and key form controls.
- Keep existing logo assets and content. Do not introduce new tracking or network requests.

## Validation
- Run npm ci, npm run typecheck, npm run build in frontend.
- Check at 360, 390, 768 and 1440px; verify keyboard focus, age confirmation, public pages, filters, admin themes and dialogs.
- Check contrast and overflow with long Chinese titles, categories and filenames using non-sensitive placeholder fixtures.
