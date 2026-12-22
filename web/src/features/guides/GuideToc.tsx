import { useEffect, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { Icon } from "../../ui";
import type { GuideSectionMeta } from "./guidesRegistry";

export interface GuideTocProps {
  sections: readonly GuideSectionMeta[];
}

/**
 * Responsive Table of Contents following Modern Web Guidance scrollspy:
 * uses CSS scroll-target-group progressive enhancement with an IntersectionObserver
 * fallback and mirrors active state via aria-current="true".
 */
export function GuideToc({ sections }: GuideTocProps) {
  const { t } = useTranslation("guides");
  const [activeId, setActiveId] = useState<string>(() => sections[0]?.id ?? "");
  const mobileDetailsRef = useRef<HTMLDetailsElement | null>(null);

  useEffect(() => {
    if (sections.length === 0 || typeof document === "undefined") {
      return;
    }

    if (typeof IntersectionObserver === "undefined") {
      return;
    }

    const targets = sections
      .map((s) => document.getElementById(s.id))
      .filter((el): el is HTMLElement => el !== null);

    if (targets.length === 0) {
      return;
    }

    const observer = new IntersectionObserver(
      (entries) => {
        for (const entry of entries) {
          if (entry.isIntersecting) {
            setActiveId(entry.target.id);
            break;
          }
        }
      },
      { rootMargin: "-20% 0px -65% 0px", threshold: 0 },
    );

    for (const target of targets) {
      observer.observe(target);
    }

    return () => observer.disconnect();
  }, [sections]);

  const handleMobileJump = (id: string) => {
    setActiveId(id);
    if (mobileDetailsRef.current) {
      mobileDetailsRef.current.open = false;
    }
  };

  if (sections.length === 0) {
    return null;
  }

  return (
    <>
      <details ref={mobileDetailsRef} className="guide-toc-mobile">
        <summary className="guide-toc-mobile-summary">
          <Icon name="chevron-down" className="icon-sm guide-toc-chevron" />
          <span>{t("toc.toggle_mobile")}</span>
        </summary>
        <nav className="guide-toc-mobile-nav" aria-label={t("toc.heading")}>
          <ol className="guide-toc-list">
            {sections.map((section) => {
              const isActive = activeId === section.id;
              return (
                <li key={section.id}>
                  <a
                    href={`#${section.id}`}
                    className={isActive ? "guide-toc-link target-current" : "guide-toc-link"}
                    aria-current={isActive ? "true" : undefined}
                    onClick={() => handleMobileJump(section.id)}
                  >
                    {t(section.labelKey)}
                  </a>
                </li>
              );
            })}
          </ol>
        </nav>
      </details>

      <aside className="guide-toc-aside">
        <nav className="guide-toc-rail" aria-label={t("toc.heading")}>
          <p className="field-kicker guide-toc-title">{t("toc.heading")}</p>
          <ol className="guide-toc-list">
            {sections.map((section) => {
              const isActive = activeId === section.id;
              return (
                <li key={section.id}>
                  <a
                    href={`#${section.id}`}
                    className={isActive ? "guide-toc-link target-current" : "guide-toc-link"}
                    aria-current={isActive ? "true" : undefined}
                    onClick={() => setActiveId(section.id)}
                  >
                    {t(section.labelKey)}
                  </a>
                </li>
              );
            })}
          </ol>
        </nav>
      </aside>
    </>
  );
}
