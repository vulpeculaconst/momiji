import "./auth.css";
import { type ReactNode, useId } from "react";
import { Divider, Surface } from "../../ui";

export interface AuthFolioCardProps {
  eyebrow?: ReactNode;
  title: ReactNode;
  lead?: ReactNode;
  footer?: ReactNode;
  children?: ReactNode;
}

/**
 * Centered carved woodblock card shell for standalone authentication and route-gate views.
 */
export function AuthFolioCard({ eyebrow, title, lead, footer, children }: AuthFolioCardProps) {
  const headingId = useId();

  return (
    <section className="auth-folio" aria-labelledby={headingId}>
      <Surface as="div" variant="carved" padding="lg" radius="squircle" className="auth-card">
        <div className="auth-card-head">
          {eyebrow && <span className="eyebrow">{eyebrow}</span>}
          <h1 id={headingId}>{title}</h1>
          {lead && <p className="hero-lead">{lead}</p>}
        </div>

        {children}

        {footer && (
          <>
            <Divider variant="inset" spacing="none" />
            <div className="auth-footer-links">{footer}</div>
          </>
        )}
      </Surface>
    </section>
  );
}
