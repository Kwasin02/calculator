export interface Key {
  /** What the button shows. */
  label: string
  /** What it inserts into the expression. */
  insert: string
  /** Accessible name, for keys whose symbol a screen reader would read poorly. */
  name?: string
  kind?: 'operator'
}

// 4 columns, laid out like a pocket calculator. √ inserts "√(" because the
// square root applies to what follows it, and a sign there needs parentheses.
export const KEYS: readonly Key[] = [
  { label: '(', insert: '(', name: 'Open parenthesis', kind: 'operator' },
  { label: ')', insert: ')', name: 'Close parenthesis', kind: 'operator' },
  { label: '%', insert: '%', name: 'Percent', kind: 'operator' },
  { label: '÷', insert: '÷', name: 'Divide', kind: 'operator' },
  { label: '7', insert: '7' },
  { label: '8', insert: '8' },
  { label: '9', insert: '9' },
  { label: '×', insert: '×', name: 'Multiply', kind: 'operator' },
  { label: '4', insert: '4' },
  { label: '5', insert: '5' },
  { label: '6', insert: '6' },
  { label: '−', insert: '−', name: 'Minus', kind: 'operator' },
  { label: '1', insert: '1' },
  { label: '2', insert: '2' },
  { label: '3', insert: '3' },
  { label: '+', insert: '+', name: 'Plus', kind: 'operator' },
  { label: '0', insert: '0' },
  { label: '.', insert: '.', name: 'Decimal point' },
  { label: 'xʸ', insert: '^', name: 'Power', kind: 'operator' },
  { label: '√', insert: '√(', name: 'Square root', kind: 'operator' },
]
