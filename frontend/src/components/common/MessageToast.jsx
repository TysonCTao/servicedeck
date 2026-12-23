export default function MessageToast({ message }) {
  return (
    <div className="message-toast-shell" role="status" aria-live="polite">
      <div className="message-toast">{message}</div>
    </div>
  );
}
