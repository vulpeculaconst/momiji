import "./LexiconSearchHeader.css";
import type { LexiconScope } from "@momiji/core/lexicon";
import type { Ref } from "react";
import { FormField } from "../../ui";
import { LexiconScopeControl } from "./LexiconScopeControl";
import { SearchSyntaxHelp } from "./SearchSyntaxHelp";

export interface LexiconSearchHeaderProps {
  scope: LexiconScope;
  inputId?: string;
  label: string;
  placeholder: string;
  clearLabel: string;
  value: string;
  inputRef?: Ref<HTMLInputElement>;
  onChange: (value: string) => void;
  onSubmit: () => void;
  onClear: () => void;
  onCompositionStart?: () => void;
  onCompositionEnd?: (value: string) => void;
  onInsertExample?: (snippet: string) => void;
  onScopeChange?: (nextScope: LexiconScope) => void;
}

/**
 * Full-width top command strip pairing the lexicon search box + syntax help with the
 * segmented scope switcher (`All | Kanji | Radicals`), always visible on desktop and mobile.
 */
export function LexiconSearchHeader({
  scope,
  inputId,
  label,
  placeholder,
  clearLabel,
  value,
  inputRef,
  onChange,
  onSubmit,
  onClear,
  onCompositionStart,
  onCompositionEnd,
  onInsertExample,
  onScopeChange,
}: LexiconSearchHeaderProps) {
  return (
    <header className="lexicon-search-header">
      <form
        className="lexicon-command-search"
        onSubmit={(event) => {
          event.preventDefault();
          onSubmit();
        }}
      >
        <div className="lexicon-command-search-row">
          <FormField id={inputId} as="search" className="lexicon-command-search-field">
            <FormField.Label className="visually-hidden">{label}</FormField.Label>
            <FormField.Input
              ref={inputRef}
              type="search"
              startIcon="search"
              placeholder={placeholder}
              autoComplete="off"
              value={value}
              onChange={(event) => onChange(event.target.value)}
              onClear={onClear}
              clearLabel={clearLabel}
              onCompositionStart={onCompositionStart}
              onCompositionEnd={
                onCompositionEnd
                  ? (event) => onCompositionEnd(event.currentTarget.value)
                  : undefined
              }
            />
          </FormField>
          <SearchSyntaxHelp scope={scope} align="end" onInsertExample={onInsertExample} />
        </div>
      </form>

      <div className="lexicon-search-header-scope">
        <LexiconScopeControl value={scope} onScopeChange={onScopeChange} />
      </div>
    </header>
  );
}
