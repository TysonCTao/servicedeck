export default function FormField({ label, children, settingsAligned = false }) {
  return <div className={`field ${settingsAligned ? "field-settings-aligned" : ""}`}><label>{label}</label><div>{children}</div></div>;
}
