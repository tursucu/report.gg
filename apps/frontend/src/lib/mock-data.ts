// Mock data generator for summoner profiles
// This will be used instead of real API calls during development

export function getMockSummonerData(region: string, gameName: string, tagLine: string) {
    // Generate consistent data based on the summoner name
    const seed = gameName.length + tagLine.length;
    const level = 100 + (seed % 300);
    const score = 70 + (seed % 30);
    const winRate = 45 + (seed % 15);

    return {
        puuid: `mock-puuid-${gameName}-${tagLine}`,
        gameName,
        tagLine,
        region,
        profileIconId: 4645 + (seed % 20), // Range of valid profile icons
        summonerLevel: level,
        score,
        winRate,
        matches: [
            {
                matchId: "TR1_1234567890",
                championName: "Ahri",
                kills: 8,
                deaths: 3,
                assists: 12,
                win: true,
                gameMode: "RANKED SOLO/DUO",
                gameCreation: Date.now() - 3600000,
            },
            {
                matchId: "TR1_1234567891",
                championName: "Zed",
                kills: 12,
                deaths: 7,
                assists: 5,
                win: false,
                gameMode: "RANKED SOLO/DUO",
                gameCreation: Date.now() - 7200000,
            },
            {
                matchId: "TR1_1234567892",
                championName: "Yasuo",
                kills: 6,
                deaths: 4,
                assists: 9,
                win: true,
                gameMode: "NORMAL",
                gameCreation: Date.now() - 10800000,
            },
            {
                matchId: "TR1_1234567893",
                championName: "Lee Sin",
                kills: 10,
                deaths: 6,
                assists: 15,
                win: true,
                gameMode: "RANKED SOLO/DUO",
                gameCreation: Date.now() - 14400000,
            },
            {
                matchId: "TR1_1234567894",
                championName: "Thresh",
                kills: 2,
                deaths: 8,
                assists: 18,
                win: false,
                gameMode: "RANKED SOLO/DUO",
                gameCreation: Date.now() - 18000000,
            },
        ],
        rggScore: {
            score,
            gpi: {
                versatility: 65 + (seed % 25),
                consistency: 70 + (seed % 20),
                aggression: 55 + (seed % 30),
                vision: 60 + (seed % 25),
                fighting: 75 + (seed % 20),
                farming: 68 + (seed % 22),
                survivability: 62 + (seed % 28),
                objectives: 58 + (seed % 32),
            },
        },
        performanceOverview: {
            score,
            goldDifferenceAt15: -150 + (seed % 500),
            goldShare: 18 + (seed % 8),
            damageShare: 22 + (seed % 10),
            soloDeaths: 2 + (seed % 5),
            soloKills: 3 + (seed % 6),
            visionScore: 25 + (seed % 20),
            mainRole: ["TOP", "JUNGLE", "MID", "ADC", "SUPPORT"][seed % 5],
            totalMatchesAnalyzed: 50 + (seed % 100),
        },
    };
}
