"use server";

import { gql } from "@apollo/client";
import { print } from "graphql";

const GET_SUMMONER_QUERY = gql`
  query GetSummoner($region: String!, $gameName: String!, $tagLine: String!) {
    getSummoner(region: $region, gameName: $gameName, tagLine: $tagLine) {
      puuid
      gameName
      tagLine
      region
      profileIconId
      summonerLevel
      lastUpdated
      score
      winRate
      matches {
        matchId
        championName
        kills
        deaths
        assists
        win
        gameMode
        gameCreation
      }
      rggScore {
        score
        gpi {
          versatility
          consistency
          aggression
          vision
          fighting
          farming
          survivability
          objectives
        }
      }
      performanceOverview {
        score
        goldDifferenceAt15
        goldShare
        damageShare
        soloDeaths
        soloKills
        visionScore
        mainRole
        totalMatchesAnalyzed
      }
    }
  }
`;

export async function getSummonerServer(region: string, gameName: string, tagLine: string) {
  try {
    const res = await fetch("http://localhost:4000/query", {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
      },
      body: JSON.stringify({
        query: print(GET_SUMMONER_QUERY),
        variables: { region, gameName, tagLine },
      }),
      cache: "no-store", // Ensure fresh data on server render, or use next: { revalidate: 60 }
    });

    if (!res.ok) {
      throw new Error(`Failed to fetch data: ${res.statusText}`);
    }

    const json = await res.json();
    if (json.errors) {
      console.error("GraphQL Errors:", JSON.stringify(json.errors, null, 2));
      return null;
    }

    return json.data.getSummoner;
  } catch (error) {
    console.error("Server API Error:", error);
    return null;
  }
}

const GET_MATCHES_QUERY = gql`
  query GetMatches($region: String!, $puuid: String!, $start: Int!, $count: Int!) {
    getMatches(region: $region, puuid: $puuid, start: $start, count: $count) {
      matchId
      championName
      kills
      deaths
      assists
      win
      gameMode
      gameCreation
    }
  }
`;

export async function getMatchesAction(region: string, puuid: string, start: number, count: number) {

  try {
    const res = await fetch("http://localhost:4000/query", {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
      },
      body: JSON.stringify({
        query: print(GET_MATCHES_QUERY),
        variables: { region, puuid, start, count },
      }),
      cache: "no-store",
    });

    if (!res.ok) {
      throw new Error(`Failed to fetch matches: ${res.statusText}`);
    }

    const json = await res.json();
    if (json.errors) {
      console.error("GraphQL Errors (getMatches):", JSON.stringify(json.errors, null, 2));
      return null;
    }

    return json.data.getMatches;
  } catch (error) {
    console.error("Server API Error (getMatches):", error);
    return null;
  }
}

const UPDATE_SUMMONER_MUTATION = gql`
  mutation UpdateSummoner($region: String!, $gameName: String!, $tagLine: String!) {
    updateSummoner(region: $region, gameName: $gameName, tagLine: $tagLine) {
        puuid
        gameName
        lastUpdated
        matches {
            matchId
            championName
            win
            kills
            deaths
            assists
            gameCreation
            gameMode
        }
    }
  }
`;

export async function updateSummonerAction(region: string, gameName: string, tagLine: string) {
  try {
    const res = await fetch("http://localhost:4000/query", {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
      },
      body: JSON.stringify({
        query: print(UPDATE_SUMMONER_MUTATION),
        variables: { region, gameName, tagLine },
      }),
      cache: "no-store",
    });

    if (!res.ok) {
      // Fallback or specific error handling
      throw new Error(`Failed to update summoner: ${res.statusText}`);
    }

    const json = await res.json();
    if (json.errors) {
      console.error("GraphQL Errors (updateSummoner):", JSON.stringify(json.errors, null, 2));
      return null;
    }

    return json.data.updateSummoner;
  } catch (error) {
    console.error("Server API Error (updateSummoner):", error);
    return null;
  }
}

const SEARCH_SUMMONERS_QUERY = gql`
  query SearchSummoners($query: String!, $region: String) {
    searchSummoners(query: $query, region: $region) {
      gameName
      tagLine
      region
      profileIconId
    }
  }
`;

export async function searchSummonersAction(query: string, region?: string) {
  console.log(`[ServerAction] Searching for: ${query} in region: ${region}`);
  try {
    // URL: Use 127.0.0.1 to avoid IPv6/IPv4 ambiguity
    const res = await fetch("http://127.0.0.1:4000/query", {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
      },
      body: JSON.stringify({
        query: print(SEARCH_SUMMONERS_QUERY),
        variables: { query, region },
      }),
      cache: "no-store",
    });

    if (!res.ok) {
      throw new Error(`Failed to search summoners: ${res.statusText}`);
    }

    const json = await res.json();
    if (json.errors) {
      console.error("GraphQL Errors (searchSummoners):", JSON.stringify(json.errors, null, 2));
      return [];
    }

    return json.data.searchSummoners || [];
  } catch (error: any) {
    console.error("Server API Error (searchSummoners):", error);
    // Return a special error item to visualize in UI
    return [{
      gameName: "CONNECTION_ERROR",
      tagLine: "ERR",
      region: "ERR",
      profileIconId: 0
    }];
  }
}

import { cookies } from "next/headers";

export async function setRegionCookie(region: string) {
  const cookieStore = await cookies();
  cookieStore.set("selectedRegion", region, {
    path: "/",
    maxAge: 60 * 60 * 24 * 365, // 1 year
    sameSite: "lax",
  });
}
