import { ContentCompound } from "../types/content";
import MyContentMolecule from "./MyContentMolecule";
import { getOrganisationConfig } from "../config/compoundConfigs";
import { CompoundConfig } from "../types/config";

interface MyContentCompoundProps {
    index: number; 
    maxCompounds: number;
    compound: ContentCompound;
}

function MyContentCompound(props: MyContentCompoundProps) {
    const {index, maxCompounds, compound} = props;

    const compConfig: CompoundConfig = getOrganisationConfig(compound.heading.text)

    let initialHiddenMoleculesArr: boolean[] = []
    for (let i = 0; i < compound.molecules.length; i++) {
        initialHiddenMoleculesArr.push(false);
    }

    const extraListItemCss = index === (maxCompounds-1) ? "" : "mb-8";
    const stubbedTimeline = (index === maxCompounds-1)
        ? <div className="absolute w-3 h-1 bg-gray-500 rounded-full -start-1.5 border border-stone-50"/>
        : <></> 

    let subheadingHTML;
    if (!compound.subheading.link) {
        subheadingHTML = <time className="text-xs md:text-sm font-normal leading-none text-gray-500">
            {compound.subheading.text}
        </time>;
    } else {
        subheadingHTML = <a
            href={ compound.subheading.link }
            target="_blank"
            rel="noopener noreferrer"
            className="text-xs md:text-sm font-normal leading-none"
        >
                { compound.subheading.text }
        </a>;
    }

    return (
        <li className={"ms-4 " + extraListItemCss}>
            <div className={`absolute w-3 h-3 ${ compConfig.bgColour } rounded-full -start-1.5 border border-stone-50`}/>
            <div className="flex flex-col gap-y-4">
                <div className="flex flex-col">
                    <span className="block text-sm md:text-base font-semibold">{ compConfig.name }</span>    
                    {subheadingHTML}
                </div>
                {compound.molecules?.map((molecule, index) => <MyContentMolecule key={index} {...{molecule}}/>)}
            </div>
            {stubbedTimeline}
        </li>
    );
}

export default MyContentCompound;