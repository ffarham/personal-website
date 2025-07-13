import { CompoundConfig } from "../types/config";

const vanguardConfig = {
    name: "Vanguard Asset Management",
    bgColour: "bg-red-700"
} as CompoundConfig;

const warwickConfig = {
    name: "University of Warwick",
    bgColour: "bg-purple-800"
} as CompoundConfig;

const glenthorneConfig = {
    name: "Glenthorne High School",
    bgColour: "bg-green-700"
} as CompoundConfig;

const relaxgoConfig = {
    name: "Relaxgo",
    bgColour: "bg-cyan-300"
}

const myStudentLoanConfig = {
    name: "My Student Loan",
    bgColour: "bg-blue-500"
} as CompoundConfig;

export const getOrganisationConfig = (orgName: string): CompoundConfig => {
    switch (orgName) {
        case "Vanguard Asset Management":
            return vanguardConfig;
        case "University of Warwick":
            return warwickConfig;
        case "Relaxgo":
            return relaxgoConfig;
        case "Glenthorne High School":
            return glenthorneConfig;
        case "My Student Loan":
            return myStudentLoanConfig;
        default:
            return {
                name: "",
                bgColour: "bg-gray-500"
            } as CompoundConfig;
    }
};