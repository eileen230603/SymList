import { useState } from "react";

export type ComboOption = {
  value: string;
  label: string;
};

type ComboInputProps = {
  value: string;
  options: ComboOption[];
  placeholder?: string;
  maxLength?: number;
  required?: boolean;
  toggleLabel: string;
  menuLabel: string;
  onChange: (value: string) => void;
};

export function ComboInput({
  value,
  options,
  placeholder,
  maxLength,
  required,
  toggleLabel,
  menuLabel,
  onChange,
}: ComboInputProps) {
  const [open, setOpen] = useState(false);

  return (
    <div
      className="combo-box select-combo"
      onBlur={(e) => {
        if (!e.currentTarget.contains(e.relatedTarget)) {
          setOpen(false);
        }
      }}
    >
      <input
        type="text"
        className="combo-text"
        required={required}
        placeholder={placeholder}
        maxLength={maxLength}
        value={value}
        onFocus={() => setOpen(true)}
        onChange={(e) => onChange(e.target.value)}
      />
      <button
        type="button"
        className="combo-arrow"
        aria-label={toggleLabel}
        aria-expanded={open}
        onClick={() => setOpen((prev) => !prev)}
      >
        ▾
      </button>

      {open && (
        <ul className="combo-menu" role="listbox" aria-label={menuLabel}>
          {options.map((opt) => {
            const active = value === opt.value;
            return (
              <li key={opt.value}>
                <button
                  type="button"
                  className={active ? "combo-option active" : "combo-option"}
                  onMouseDown={(e) => e.preventDefault()}
                  onClick={() => {
                    onChange(opt.value);
                    setOpen(false);
                  }}
                >
                  <span className="combo-code">{opt.value}</span>
                  <span>{opt.label}</span>
                </button>
              </li>
            );
          })}
        </ul>
      )}
    </div>
  );
}