import './ui.css';

/** A few mutually exclusive choices shown side by side, like iOS. One choice can be locked on its own
 *  (disabled) and can carry a green "running" dot (live) next to its words. Each word keeps the width
 *  of its bold (chosen) form, so choosing never moves what sits beside the control (change 0247). */
export function SegmentedControl<T extends string>({ value, options, onChange, label, disabled, full }: {
  value: T; options: { value: T; label: string; title?: string; disabled?: boolean; live?: boolean }[];
  onChange: (value: T) => void;
  label: string; disabled?: boolean; full?: boolean;
}) {
  return <div className={`segmented-control${full ? ' full' : ''}`} role="radiogroup" aria-label={label}>
    {options.map(option => <button key={option.value} type="button" role="radio" aria-checked={value === option.value}
      className={value === option.value ? 'active' : ''} disabled={disabled || option.disabled}
      title={option.title} onClick={() => onChange(option.value)}><span className="segment-word" data-text={option.label}>{option.label}</span>
      {option.live && <><span className="live-dot segment-live" aria-hidden /><span className="sr-only"> (running)</span></>}</button>)}
  </div>;
}
