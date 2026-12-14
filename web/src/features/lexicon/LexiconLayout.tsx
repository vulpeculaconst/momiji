import "./LexiconLayout.css";
import { Outlet } from "react-router";

export function LexiconLayout() {
  return (
    <div className="lexicon-shell">
      <div className="lexicon-outlet">
        <Outlet />
      </div>
    </div>
  );
}
