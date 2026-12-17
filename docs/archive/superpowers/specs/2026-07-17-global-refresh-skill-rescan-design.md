# Global Refresh Skill Rescan Design

## Problem

The global Refresh button has no click handler. Skill list requests reuse the backend's in-memory snapshot, so a valid Skill copied into the canonical store while the backend is running remains invisible until `POST /api/skills/scan` is called.

## Design

The Sidebar Refresh button uses the existing `useScanSkillsMutation`. Clicking it performs a user-scope filesystem scan. The existing mutation success handler invalidates both managed and review Skill list queries, updating the page and Sidebar counts from the new snapshot.

While scanning, the button is disabled and its refresh icon spins. Repeated clicks cannot start concurrent scans. Scan errors remain available through the mutation error state and do not alter the manifest or current snapshot.

No automatic watcher and no scan-on-every-list-request are added.

## Verification

- Component test proves Refresh invokes the scan mutation once.
- Component test proves pending state disables Refresh.
- Existing scan API and query mutation tests remain green.
- Browser verification proves a manually copied canonical Skill appears under Needs review after Refresh.
