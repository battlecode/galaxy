import type React from "react";
import type { TournamentSubmission } from "../../../api/_autogen";
import type { Maybe } from "../../../utils/utilTypes";
import { NavLink } from "react-router-dom";
import { dateTime } from "../../../utils/dateTime";
import Table from "../../Table";
import { useEpisodeId } from "contexts/EpisodeContext";
import { useEpisodeInfo } from "api/episode/useEpisode";
import { LANGUAGE_LABELS, allowsLanguageChoice } from "utils/language";

interface TourneySubTableProps {
  data: Maybe<TournamentSubmission[]>;
  loading: boolean;
}

const TourneySubTable: React.FC<TourneySubTableProps> = ({ data, loading }) => {
  const { episodeId } = useEpisodeId();
  const episode = useEpisodeInfo({ id: episodeId });
  const showLanguage = episode.isSuccess && allowsLanguageChoice(episode.data);

  return (
    <Table
      data={data ?? []}
      loading={loading}
      keyFromValue={(match) =>
        match.tournament.toString() + "match" + match.id.toString()
      }
      columns={[
        {
          header: "Tournament",
          key: "tournament",
          value: (sub) => sub.tournament,
        },
        {
          header: "Submitted At",
          key: "submitted_at",
          value: (sub) => dateTime(sub.created).localFullString,
        },
        {
          header: "Description",
          key: "description",
          value: (sub) => sub.description,
        },
        {
          header: "Package Name",
          key: "package",
          value: (sub) => sub._package,
        },
        ...(showLanguage
          ? [
              {
                header: "Language",
                key: "language",
                value: (sub: TournamentSubmission) =>
                  LANGUAGE_LABELS[sub.language],
              },
            ]
          : []),
        {
          header: "Submitter",
          key: "submitter",
          value: (sub) => (
            <NavLink to={`/user/${sub.user}`} className="hover:underline">
              {sub.username}
            </NavLink>
          ),
        },
      ]}
    />
  );
};

export default TourneySubTable;
