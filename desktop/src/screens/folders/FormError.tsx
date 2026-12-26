export function FormError({ id, message }: { id?: string; message: string | null }) {
  return message ? (
    <p id={id} className="form-error" role="alert" title={message}>
      {message}
    </p>
  ) : null;
}
