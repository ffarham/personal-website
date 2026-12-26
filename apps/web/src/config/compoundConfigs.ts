import { CompoundConfig } from "../types/config";

// EXPERIENCE
const vanguardConfig = {
    name: "Vanguard Asset Management",
    bgColour: "bg-red-700"
} as CompoundConfig;

const relaxgoConfig = {
    name: "Relaxgo",
    bgColour: "bg-cyan-300"
}

// PROJECTS
const myStudentLoanConfig = {
    name: "My Student Loan",
    bgColour: "bg-blue-500"
} as CompoundConfig;

const searchEngine = {
    name: "Search Engine",
    bgColour: "bg-gray-800"
}


// EDUCATION 
const glenthorneConfig = {
    name: "Glenthorne High School",
    bgColour: "bg-green-700"
} as CompoundConfig;

const cfiConfig = {
    name: "Corporate Finance Institute (CFI)",
    bgColour: "bg-blue-800"
}

const awsConfig = {
    name: "Amazon Web Services (AWS)",
    bgColour: "bg-orange-400"
}

// SHARED
const warwickConfig = {
    name: "University of Warwick",
    bgColour: "bg-purple-800"
} as CompoundConfig;


export const getOrganisationConfig = (orgName: string): CompoundConfig => {
    switch (orgName) {
        // EXPERIENCE
        case "Vanguard Asset Management":
            return vanguardConfig;
        case "Relaxgo":
            return relaxgoConfig;

        // PROJECTS
        case "My Student Loan":
            return myStudentLoanConfig;
        case "Search Engine":
            return searchEngine;
        
        // EDUCATION
        case "Glenthorne High School":
            return glenthorneConfig;
        case "Corporate Finance Institute (CFI)":
            return cfiConfig;
        case "Amazon Web Services (AWS)":
            return awsConfig;
        
        // SHARED
        case "University of Warwick":
            return warwickConfig;

        default:
            return {
                name: "",
                bgColour: "bg-gray-500"
            } as CompoundConfig;
    }
};