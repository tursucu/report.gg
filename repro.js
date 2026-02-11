const fetch = require('node-fetch'); // Assuming node env, might need to use built-in fetch if node 18+

const query = `
  query GetSummoner($region: String!, $gameName: String!, $tagLine: String!) {
    getSummoner(region: $region, gameName: $gameName, tagLine: $tagLine) {
      puuid
      gameName
      tagLine
      region
      score
      matches {
        matchId
        championName
        kills
        deaths
        assists
        win
      }
      rggScore {
        score
        gpi {
            versatility
        }
      }
      performanceOverview {
        score
      }
    }
  }
`;

// Replace these with the user's values if known, or generic
const variables = {
    region: "EUW1", // or whatever region user uses, e.g. "EUW" mapped to "EUW1" internally? 
    // Wait, core-api implementation maps "TR" -> "tr1", "EUW" -> "euw1" inside resolver?
    // Let's rely on what the frontend sends. The frontend sends "EUW" usually.
    // The resolver does `region := params.region`.
    // The previous logs showed "Manual Refresh Requested for y EUW". "y" might be gameName.
    // Let's try to reproduce with a known summoner or random one if I don't know the exact one.
    // User logs showed "y EUW". gameName="y", tagLine="EUW"?
    // Or maybe just "Tursucu" "TR1"?
    gameName: "Tursucu",
    tagLine: "TR1",
    region: "TR1"
};

async function run() {
    try {
        const res = await fetch("http://localhost:4000/query", {
            method: "POST",
            headers: { "Content-Type": "application/json" },
            body: JSON.stringify({ query, variables })
        });
        const json = await res.json();
        console.log("Status:", res.status);
        if (json.errors) {
            console.log("Errors:", JSON.stringify(json.errors, null, 2));
        } else {
            console.log("Data:", JSON.stringify(json.data, null, 2));
        }
    } catch (e) {
        console.error(e);
    }
}

run();
