import { render } from "preact";
import { openDatabase } from "../kit/database.ts";
import { language, t } from "../kit/language.ts";
import "../kit/install-button.js";
import "../kit/tokens.css";
import "../kit/base.css";
import "./app.css";
import { App } from "./app.tsx";
import { APP_ID, type AppSchema, MIGRATIONS } from "./data.ts";
import { UpdateNotice } from "./update-notice.tsx";

document.documentElement.lang = language;

try {
  const database = await openDatabase<AppSchema>(APP_ID, MIGRATIONS);
  render(<App database={database} initial={await database.read()} />, document.body);
} catch (error) {
  console.error(error);
  // An update has to stay possible here, because it may be what fixes the problem.
  render(
    <>
      <UpdateNotice />
      <main>
        <h1>{t("Your data can't be opened")}</h1>
        <p>{t("Nothing was deleted. Close all windows of this app and open it again.")}</p>
        <button type="button" class="primary" onClick={() => location.reload()}>
          {t("Try again")}
        </button>
      </main>
    </>,
    document.body,
  );
}
