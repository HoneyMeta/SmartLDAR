import type { Component } from 'vue'

// Parts of the interface that only the commercial edition has (docs/editions.md). The open
// edition resolves '@pro' to open.ts, the commercial build (SMARTLDAR_EDITION=pro) to src/pro.
export interface Edition {
  edition: 'open' | 'commercial'
  // Regulator export card on the reports page; props: ent (enterprise id).
  RegExport?: Component
  // "Ask the customizer" card on the change set page; emits drafted(changeset, trial).
  ExtDraft?: Component
}
